package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"metafrazo/practice"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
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
	a.complete = func(_ string, input, output any) error {
		switch data := input.(type) {
		case practice.Generation:
			response := `{"English":"I take the train.","Focus":"present tense"}`
			if data.Language == "German" {
				response = `{"English":"I go to the market with my sister.","Focus":"dative"}`
			} else if len(data.RecentPrompts) > 0 {
				response = `{"English":"I do not drink tea.","Focus":"negation"}`
			}
			return json.Unmarshal([]byte(response), output)
		case evaluation:
			response := `{"Verdict":"Correct","Suggestion":"Je prends le train.","Feedback":"Well done.","Used":true}`
			if data.Language == "German" {
				switch data.Answer {
				case "ich gehe mit meiner Schwester zum Markt.":
					response = `{"Verdict":"Minor issue","Suggestion":"Ich gehe mit meiner Schwester zum Markt.","Feedback":"Check capitalization.","Used":true}`
				case "Ich gehe mit meine Schwester zum Markt.":
					response = `{"Verdict":"Incorrect","Suggestion":"Ich gehe mit meiner Schwester zum Markt.","Feedback":"Check the dative.","Used":false}`
				default:
					response = `{"Verdict":"Correct","Suggestion":"Ich gehe mit meiner Schwester zum Markt.","Feedback":"Well done.","Used":true}`
				}
			}
			return json.Unmarshal([]byte(response), output)
		}
		return errors.New("unexpected request")
	}
	a.missingKey = false
	return a
}

func currentID(t *testing.T, a *app, language string) string {
	t.Helper()
	attempts, err := a.attempts(language)
	if err != nil || len(attempts) == 0 {
		t.Fatalf("missing attempt for %s: %v", language, err)
	}
	id, err := uuid.Parse(attempts[0].ID)
	if err != nil || id.Version() != 4 {
		t.Fatalf("expected UUIDv4, got %q", attempts[0].ID)
	}
	return attempts[0].ID
}

func TestDeleteSelectedAttempts(t *testing.T) {
	a := testApp(t, ":memory:")
	first, second, third := uuid.NewString(), uuid.NewString(), uuid.NewString()
	if _, err := a.db.Exec(`INSERT INTO attempts (id, language, english, focus, reason)
		VALUES (?, 'French', 'First', '', ''), (?, 'French', 'Second', '', ''), (?, 'French', 'Third', '', '')`, first, second, third); err != nil {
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
		{"id=" + first + "&id=bad", 400, 3},
		{"id=" + first + "&id=" + uuid.NewString(), 400, 3},
		{"id=" + first + "&id=" + first + "&id=" + third, 303, 1},
	} {
		req := httptest.NewRequest("POST", "/history/delete", strings.NewReader(test.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != test.status {
			t.Fatalf("%q returned %d", test.body, w.Code)
		}
		attempts, err := a.attempts("")
		if err != nil || len(attempts) != test.remaining || (test.remaining == 1 && attempts[0].ID != second) {
			t.Fatalf("%q left %v, %v", test.body, attempts, err)
		}
	}
}

func TestMissingAPIKey(t *testing.T) {
	a := testApp(t, ":memory:")
	request(t, a, "/", nil)
	a.complete = openAI("", defaultModel)
	a.missingKey = true
	request(t, a, "/", nil)
	form := url.Values{"language": {"French"}, "id": {currentID(t, a, "French")}, "action": {"check"}, "answer": {"Bonjour"}}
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
	complete := a.complete
	a.complete = func(prompt string, input, output any) error {
		if _, ok := input.(practice.Generation); !ok {
			t.Fatal("skip triggered evaluation")
		}
		return complete(prompt, input, output)
	}
	initial := request(t, a, "/", nil).Body.String()
	if !strings.Contains(initial, `value="skip" formnovalidate`) {
		t.Fatal("missing skip button")
	}
	form := url.Values{"language": {"French"}, "id": {currentID(t, a, "French")}, "action": {"skip"}}
	updated := request(t, a, "/practice", form).Body.String()
	attempts, err := a.attempts("French")
	if err != nil || len(attempts) != 1 || attempts[0].ID == form.Get("id") || attempts[0].Answer != "" {
		t.Fatalf("unexpected history after skip: %v, %v", attempts, err)
	}
	prompt := attempts[0].English
	if strings.Contains(initial, prompt) || !strings.Contains(updated, prompt) ||
		!strings.Contains(updated, "Total <strong>0</strong>") ||
		!strings.Contains(request(t, a, "/", nil).Body.String(), prompt) {
		t.Fatal("skip did not replace the current sentence")
	}
}

func TestCustomExercise(t *testing.T) {
	path := filepath.Join(t.TempDir(), "practice.db")
	a := testApp(t, path)
	initial := request(t, a, "/", nil).Body.String()
	if !strings.Contains(initial, `placeholder="Insert custom instructions"`) || strings.Contains(initial, "data-custom") {
		t.Fatal("missing practice request")
	}
	const preference = "Three sentences to join with connectors"
	const passage = "It rained. We stayed home. We played cards."
	fail := true
	a.complete = func(prompt string, input, output any) error {
		data := input.(practice.Generation)
		if data.PracticeRequest != preference || strings.Contains(prompt, preference) || !strings.Contains(prompt, "PracticeRequest") {
			t.Fatal("unexpected generation request", data, prompt)
		}
		if fail {
			return errors.New("generation failed")
		}
		return json.Unmarshal([]byte(`{"english":"It rained. We stayed home. We played cards.","focus":"connectors"}`), output)
	}
	form := url.Values{"language": {"French"}, "id": {currentID(t, a, "French")}, "action": {"skip"}, "practiceRequest": {" " + preference}}
	failed := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(failed, preference) || !strings.Contains(failed, "generation failed") {
		t.Fatal("lost practice request on failure")
	}
	fail = false
	html := request(t, a, "/practice", form).Body.String()
	attempts, err := a.attempts("French")
	if err != nil || len(attempts) != 1 || attempts[0].Focus != "connectors" || !strings.Contains(html, passage) || !strings.Contains(html, "data-custom") {
		t.Fatal("unexpected customized exercise", attempts, err)
	}
	a = testApp(t, path)
	if !strings.Contains(request(t, a, "/", nil).Body.String(), preference) {
		t.Fatal("custom prompt lost after restart")
	}
	form.Set("id", attempts[0].ID)
	form.Del("practiceRequest")
	complete := a.complete
	a.complete = func(prompt string, input, output any) error {
		if input.(practice.Generation).PracticeRequest != preference {
			t.Fatal("custom prompt missing from next generation")
		}
		return complete(prompt, input, output)
	}
	request(t, a, "/practice", form)
	a.complete = complete
	form.Set("id", currentID(t, a, "French"))
	form.Set("practiceRequest", " ")
	html = request(t, a, "/practice", form).Body.String()
	if strings.Contains(html, "data-custom") || strings.Contains(html, preference) {
		t.Fatal("custom prompt still active after clearing")
	}
}

func TestRetryAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "practice.db")
	a := testApp(t, path)
	request(t, a, "/", nil)
	answer := "  Je prends le train.\r\n"
	a.complete = func(_ string, input, output any) error {
		saved, err := a.attempts("French")
		if err != nil || saved[0].Answer != answer || saved[0].Verdict != "" {
			t.Fatal("answer not committed")
		}
		return errors.New("offline")
	}
	form := url.Values{"language": {"French"}, "id": {currentID(t, a, "French")}, "action": {"check"}, "answer": {answer}}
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
	form := url.Values{"language": {"German"}, "id": {currentID(t, a, "German")}, "action": {"check"}, "answer": {"ich gehe mit meiner Schwester zum Markt."}}
	feedback := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(feedback, "Minor issue") || !strings.Contains(feedback, "capitalization") {
		t.Fatal(feedback)
	}
	history := request(t, a, "/history", nil).Body.String()
	if !strings.Contains(history, "Minor issue") {
		t.Fatal(history)
	}
}

func TestTranslationCounts(t *testing.T) {
	a := testApp(t, ":memory:")
	if _, err := a.db.Exec(`INSERT INTO attempts (id, language, english, focus, reason, answer, translated_at) VALUES
		('one', 'French', 'Yes', '', '', 'Oui', CURRENT_TIMESTAMP),
		('two', 'French', 'No', '', '', 'Non', CURRENT_TIMESTAMP),
		('old', 'French', 'Yesterday', '', '', 'Hier', datetime('now', '-1 day'))`); err != nil {
		t.Fatal(err)
	}
	check := func(form url.Values, total, today string) {
		t.Helper()
		html := request(t, a, "/practice", form).Body.String()
		if !strings.Contains(html, "Total <strong>"+total+"</strong>") ||
			!strings.Contains(html, "Today <strong>"+today+"</strong>") {
			t.Fatalf("expected %s total and %s today, got %s", total, today, html)
		}
	}
	check(url.Values{"language": {"French"}}, "3", "2")
	check(url.Values{"language": {"German"}}, "0", "0")
	form := url.Values{"language": {"German"}, "id": {currentID(t, a, "German")}, "answer": {"Hallo"}}
	for _, action := range []string{"check", "retry", "check", "next"} {
		form.Set("action", action)
		check(form, "1", "1")
	}
	check(url.Values{"language": {"French"}}, "3", "2")
}

func TestGermanFeedbackAndHistory(t *testing.T) {
	a := testApp(t, ":memory:")
	page := request(t, a, "/practice", url.Values{"language": {"German"}}).Body.String()
	if !strings.Contains(page, "Translate into German") || !strings.Contains(page, "market") {
		t.Fatal(page)
	}
	form := url.Values{"language": {"German"}, "id": {currentID(t, a, "German")}, "action": {"check"}, "answer": {"Ich gehe mit meine Schwester zum Markt."}}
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

func TestGenerationFailureKeepsCurrentExercise(t *testing.T) {
	a := testApp(t, ":memory:")
	complete := a.complete
	a.complete = openAI("", defaultModel)
	if html := request(t, a, "/", nil).Body.String(); !strings.Contains(html, "OPENAI_API_KEY") || strings.Contains(html, "textarea") {
		t.Fatal(html)
	}
	a.complete = complete
	request(t, a, "/", nil)
	a.complete = func(_ string, input, output any) error {
		return json.Unmarshal([]byte(`{"English":"I take the train!","Focus":"present tense"}`), output)
	}
	form := url.Values{"language": {"French"}, "id": {currentID(t, a, "French")}, "action": {"skip"}}
	html := request(t, a, "/practice", form).Body.String()
	attempts, err := a.attempts("French")
	if err != nil || len(attempts) != 1 || attempts[0].ID != form.Get("id") || !strings.Contains(html, "repeated a recent prompt") {
		t.Fatal(attempts, err, html)
	}
}

func TestEvaluationPrompt(t *testing.T) {
	attempt := practice.Attempt{Language: "German", Answer: "My answer"}
	_, err := gradeAnswer(attempt, func(prompt string, input, output any) error {
		if !strings.Contains(prompt, "into German") || strings.Contains(prompt, attempt.Answer) {
			t.Fatal(prompt)
		}
		data, err := json.Marshal(input)
		if err != nil || string(data) != `{"language":"German","english":"","focus":"","answer":"My answer"}` {
			t.Fatal(string(data), err)
		}
		return json.Unmarshal([]byte(`{"verdict":"Incorrect","suggestion":"Hallo","feedback":"Use German.","used":false}`), output)
	})
	if err != nil {
		t.Fatal(err)
	}
}
