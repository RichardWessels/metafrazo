package main

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"metafrazo/practice"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func testApp(t *testing.T, path string) *app {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a, err := open(db, "", defaultModel)
	if err != nil {
		t.Fatal(err)
	}
	a.evaluate = practice.Evaluate
	a.missingKey = false
	return a
}

func TestDeleteSelectedAttempts(t *testing.T) {
	a := testApp(t, ":memory:")
	if _, err := a.db.Exec(`INSERT INTO attempts (language, english, focus, reason)
		VALUES ('French', 'First', '', ''), ('French', 'Second', '', ''), ('French', 'Third', '', '')`); err != nil {
		t.Fatal(err)
	}
	history := request(t, a, "/history", nil).Body.String()
	if strings.Count(history, `type="checkbox" name="id"`) != 3 {
		t.Fatal(history)
	}
	for _, test := range []struct {
		body      string
		status    int
		remaining int
	}{
		{"", 400, 3},
		{"id=1&id=bad", 400, 3},
		{"id=1&id=3", 303, 1},
	} {
		req := httptest.NewRequest("POST", "/history/delete", strings.NewReader(test.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != test.status {
			t.Fatalf("%q returned %d", test.body, w.Code)
		}
		attempts, err := a.attempts("")
		if err != nil || len(attempts) != test.remaining || (test.remaining == 1 && attempts[0].ID != 2) {
			t.Fatalf("%q left %v, %v", test.body, attempts, err)
		}
	}
}

func TestMissingAPIKey(t *testing.T) {
	a := testApp(t, ":memory:")
	a.evaluate = openAIGrader("", defaultModel)
	a.missingKey = true
	request(t, a, "/", nil)
	form := url.Values{"language": {"French"}, "id": {"1"}, "action": {"check"}, "answer": {"Bonjour"}}
	html := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(html, "Set <code>OPENAI_API_KEY</code> in <code>.env</code>") || !strings.Contains(html, "Retry") {
		t.Fatal(html)
	}
	if !strings.Contains(request(t, a, "/", nil).Body.String(), "Set <code>OPENAI_API_KEY</code>") {
		t.Fatal("missing key instructions disappeared after reload")
	}
}

func request(t *testing.T, a *app, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	method := "GET"
	if form != nil {
		method = "POST"
	}
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if form != nil {
		req.Header.Set("X-Partial", "true")
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	return w
}

func TestSkipExercise(t *testing.T) {
	a := testApp(t, filepath.Join(t.TempDir(), "practice.db"))
	a.evaluate = func(x practice.Attempt) (practice.Attempt, error) {
		t.Fatal("skip triggered evaluation")
		return x, nil
	}
	initial := request(t, a, "/", nil).Body.String()
	if !strings.Contains(initial, `value="skip" formnovalidate`) {
		t.Fatal("missing skip button")
	}
	form := url.Values{"language": {"French"}, "id": {"1"}, "action": {"skip"}}
	updated := request(t, a, "/practice", form).Body.String()
	attempts, err := a.attempts("French")
	if err != nil || len(attempts) != 1 || attempts[0].ID == 1 || attempts[0].Answer != "" {
		t.Fatalf("unexpected history after skip: %v, %v", attempts, err)
	}
	prompt := attempts[0].English
	if strings.Contains(initial, prompt) || !strings.Contains(updated, prompt) ||
		!strings.Contains(updated, "Sentence <strong>1</strong>") ||
		!strings.Contains(request(t, a, "/", nil).Body.String(), prompt) {
		t.Fatal("skip did not replace the current sentence")
	}
}

func TestRetryAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "practice.db")
	a := testApp(t, path)
	request(t, a, "/", nil)
	answer := "  Je prends habituellement le train pour aller au travail.\r\n"
	a.evaluate = func(x practice.Attempt) (practice.Attempt, error) {
		saved, err := a.attempts("French")
		if err != nil || saved[0].Answer != answer || saved[0].Verdict != "" {
			t.Fatal("answer not committed")
		}
		return x, errors.New("offline")
	}
	form := url.Values{"language": {"French"}, "id": {"1"}, "action": {"check"}, "answer": {answer}}
	if !strings.Contains(request(t, a, "/practice", form).Body.String(), "Retry") {
		t.Fatal("missing retry")
	}
	if err := a.db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := testApp(t, path)
	if !strings.Contains(request(t, reopened, "/", nil).Body.String(), "Retry") {
		t.Fatal("unfinished attempt missing")
	}
	form.Del("answer")
	form.Set("action", "recheck")
	if !strings.Contains(request(t, reopened, "/practice", form).Body.String(), "Correct") {
		t.Fatal("retry failed")
	}
	form.Set("action", "next")
	request(t, reopened, "/practice", form)
	request(t, reopened, "/practice", url.Values{"language": {"German"}})
	if !strings.Contains(request(t, reopened, "/", nil).Body.String(), "market") {
		t.Fatal("language not saved")
	}
	rows, err := csv.NewReader(request(t, reopened, "/csv", nil).Body).ReadAll()
	if err != nil || len(rows) != 4 || rows[3][7] != "Correct" || rows[2][4] != "negation" {
		t.Fatal(rows, err)
	}
}

func TestMinorIssue(t *testing.T) {
	a := testApp(t, ":memory:")
	request(t, a, "/practice", url.Values{"language": {"German"}})
	form := url.Values{"language": {"German"}, "id": {"1"}, "action": {"check"}, "answer": {"ich gehe mit meiner Schwester zum Markt."}}
	feedback := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(feedback, "Minor issue") || !strings.Contains(feedback, "capitalization") {
		t.Fatal(feedback)
	}
	history := request(t, a, "/history", nil).Body.String()
	if !strings.Contains(history, "Minor issue") {
		t.Fatal(history)
	}
}

func TestGermanFeedbackAndHistory(t *testing.T) {
	a := testApp(t, ":memory:")
	page := request(t, a, "/practice", url.Values{"language": {"German"}}).Body.String()
	if !strings.Contains(page, "Translate into German") || !strings.Contains(page, "market") {
		t.Fatal(page)
	}
	form := url.Values{"language": {"German"}, "id": {"1"}, "action": {"check"}, "answer": {"Ich gehe mit meine Schwester zum Markt."}}
	feedback := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(feedback, "Incorrect") || !strings.Contains(feedback, "mit meiner Schwester") {
		t.Fatal(feedback)
	}
	history := request(t, a, "/history", nil).Body.String()
	if !strings.Contains(history, form.Get("answer")) || !strings.Contains(history, "mit meiner Schwester") {
		t.Fatal(history)
	}
	attempts, err := a.attempts("German")
	if err != nil || len(attempts) != 1 || attempts[0].Reason == "" {
		t.Fatal("missing selection reason", err)
	}
	for _, html := range []string{page, history} {
		if strings.Contains(html, attempts[0].Reason) || strings.Contains(html, "Why this sentence?") {
			t.Fatal("selection reason shown in UI")
		}
	}

	form.Set("action", "retry")
	editor := request(t, a, "/practice", form).Body.String()
	if strings.Contains(editor, "readonly") || strings.Contains(editor, "Incorrect") || !strings.Contains(editor, "Check translation") {
		t.Fatal(editor)
	}
	form.Set("action", "check")
	form.Set("answer", "Ich gehe mit meiner Schwester zum Markt.")
	if !strings.Contains(request(t, a, "/practice", form).Body.String(), "Correct") {
		t.Fatal("replacement answer was not graded")
	}
	updated, err := a.attempts("German")
	if err != nil || len(updated) != 1 || updated[0].ID != attempts[0].ID || updated[0].Answer != form.Get("answer") {
		t.Fatal(updated, err)
	}
}
