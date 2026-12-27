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
	a, err := open(db)
	if err != nil {
		t.Fatal(err)
	}
	return a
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
	form.Set("action", "retry")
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

func TestGermanFeedbackAndHistory(t *testing.T) {
	a := testApp(t, ":memory:")
	page := request(t, a, "/practice", url.Values{"language": {"German"}}).Body.String()
	if !strings.Contains(page, "Translate into German") || !strings.Contains(page, "market") {
		t.Fatal(page)
	}
	form := url.Values{"language": {"German"}, "id": {"1"}, "action": {"check"}, "answer": {"Ich gehe mit meine Schwester zum Markt."}}
	feedback := request(t, a, "/practice", form).Body.String()
	if !strings.Contains(feedback, "Revise") || !strings.Contains(feedback, "mit meiner Schwester") {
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
}
