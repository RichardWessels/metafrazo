package main

import (
	"database/sql"
	"embed"
	"html/template"
	"net/http"
	"strings"
	"sync"

	"metafrazo/practice"

	"github.com/google/uuid"
)

//go:embed page.html assets/*
var files embed.FS
var views = template.Must(template.ParseFS(files, "page.html"))

type app struct {
	*http.ServeMux
	db         *sql.DB
	missingKey bool
	mu         sync.Mutex
	complete   func(string, any, any) error
}

type page struct {
	Language        string
	Current         practice.Attempt
	History         []practice.Attempt
	Total           int
	Today           int
	Review          bool
	GenerationError string
	PracticeRequest string
}

//go:embed schema.sql
var schema string

func open(db *sql.DB, key, model string) (*app, error) {
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	if err := migrateTranslationDates(db); err != nil {
		return nil, err
	}
	a := &app{ServeMux: http.NewServeMux(), db: db, complete: openAI(key, model), missingKey: key == ""}
	a.Handle("GET /assets/", http.FileServerFS(files))
	a.HandleFunc("GET /{$}", serve(a.handlePractice))
	a.HandleFunc("POST /practice", serve(a.handlePractice))
	a.HandleFunc("GET /history", serve(a.history))
	a.HandleFunc("POST /history/delete", serve(a.deleteAttempts))
	a.HandleFunc("POST /history/{id}/delete", serve(a.deleteAttempts))
	a.HandleFunc("GET /csv", serve(a.csv))
	return a, nil
}

func migrateTranslationDates(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists bool
	err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM pragma_table_info('attempts') WHERE name='translated_at')`).Scan(&exists)
	if err != nil || exists {
		return err
	}
	if _, err := tx.Exec("ALTER TABLE attempts ADD COLUMN translated_at TEXT"); err != nil {
		return err
	}
	// Older attempts only recorded the exercise creation time.
	if _, err := tx.Exec("UPDATE attempts SET translated_at=date WHERE answer<>''"); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *app) deleteAttempts(w http.ResponseWriter, r *http.Request) error {
	ids := []string{r.PathValue("id")}
	if ids[0] == "" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid selection", http.StatusBadRequest)
			return nil
		}
		ids = r.PostForm["id"]
	}
	if len(ids) == 0 {
		http.Error(w, "Select at least one attempt", http.StatusBadRequest)
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		var deletedID string
		err := tx.QueryRowContext(r.Context(), "DELETE FROM attempts WHERE id=? RETURNING id", id).Scan(&deletedID)
		if err == sql.ErrNoRows {
			http.Error(w, "Selected attempt not found", http.StatusBadRequest)
			return nil
		}
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	http.Redirect(w, r, "/history", http.StatusSeeOther)
	return nil
}

func (a *app) attempts(language string) ([]practice.Attempt, error) {
	rows, err := a.db.Query(`
 SELECT id, date, language, english, focus, reason, answer, verdict, suggestion, feedback, topic, used
 FROM attempts WHERE language=? OR ?='' ORDER BY rowid DESC`, language, language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []practice.Attempt
	for rows.Next() {
		var x practice.Attempt
		if err := rows.Scan(&x.ID, &x.Date, &x.Language, &x.English, &x.Focus, &x.Reason,
			&x.Answer, &x.Verdict, &x.Suggestion, &x.Feedback, &x.Topic, &x.Used); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

func serve(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if err := handler(w, r); err != nil {
			http.Error(w, "Could not save or load practice. Please reload.", http.StatusInternalServerError)
		}
	}
}

func (a *app) history(w http.ResponseWriter, _ *http.Request) error {
	history, err := a.attempts("")
	if err != nil {
		return err
	}
	return views.ExecuteTemplate(w, "page", page{History: history, Review: true})
}

func (a *app) handlePractice(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	action := r.PostForm.Get("action")
	lang := r.Form.Get("language")
	if action == "" && (lang == "French" || lang == "German") {
		if _, err := a.db.Exec("UPDATE preferences SET language=? WHERE id=1", lang); err != nil {
			return err
		}
	} else if err := a.db.QueryRow("SELECT language FROM preferences WHERE id=1").Scan(&lang); err != nil {
		return err
	}
	list, err := a.attempts(lang)
	if err != nil {
		return err
	}
	p := page{Language: lang}
	if len(list) > 0 {
		p.Current = list[0]
	}
	if action != "" {
		id := r.PostForm.Get("id")
		if len(list) == 0 || id != p.Current.ID || r.PostForm.Get("language") != lang {
			http.Error(w, "This attempt has changed. Reload to continue.", http.StatusConflict)
			return nil
		}
	}
	grading := action == "check" || action == "recheck"
	if err := a.db.QueryRow("SELECT custom_prompt FROM practice_settings WHERE id=1").Scan(&p.PracticeRequest); err != nil {
		return err
	}
	if r.PostForm.Has("practiceRequest") {
		request := strings.TrimSpace(r.PostForm.Get("practiceRequest"))
		if request != p.PracticeRequest {
			if _, err := a.db.Exec("UPDATE practice_settings SET custom_prompt=? WHERE id=1", request); err != nil {
				return err
			}
			p.PracticeRequest = request
		}
	}
	skip := action == "skip" && p.Current.Answer == "" && p.Current.Verdict == ""
	if len(list) == 0 || skip || (action == "next" && p.Current.Verdict != "") {
		next, err := practice.GenerateWithRequest(lang, list, p.PracticeRequest, a.complete)
		if err != nil {
			p.GenerationError = err.Error()
		} else {
			p.Current, err = a.createAttempt(next, list, skip)
			if err != nil {
				return err
			}
		}
	} else if action == "retry" {
		_, err := a.db.Exec(`UPDATE attempts SET answer='', verdict='', suggestion='', feedback='', topic='', used=0 WHERE id=?`, p.Current.ID)
		if err != nil {
			return err
		}
		p.Current.Answer, p.Current.Verdict, p.Current.Suggestion = "", "", ""
		p.Current.Feedback, p.Current.Topic, p.Current.Used = "", "", false
	} else if grading && p.Current.Verdict == "" {
		if err := a.gradeAttempt(&p.Current, action, r.PostForm.Get("answer")); err != nil {
			return err
		}
	}
	if a.missingKey && p.Current.Verdict == "" && p.Current.Answer != "" {
		p.Current.Feedback = missingKeyMessage
	}
	err = a.db.QueryRow(`SELECT count(*),
		count(*) FILTER (WHERE date(translated_at, 'localtime')=date('now', 'localtime'))
		FROM attempts WHERE language=? AND translated_at IS NOT NULL`, lang).Scan(&p.Total, &p.Today)
	if err != nil {
		return err
	}
	if r.Header.Get("X-Partial") == "true" {
		if grading {
			return views.ExecuteTemplate(w, "graded", p)
		}
		return views.ExecuteTemplate(w, "practice", p)
	}
	if r.Method == "POST" && p.GenerationError == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	}
	return views.ExecuteTemplate(w, "page", p)
}

func (a *app) createAttempt(next practice.Attempt, history []practice.Attempt, skip bool) (practice.Attempt, error) {
	tx, err := a.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()
	if skip {
		if _, err := tx.Exec("DELETE FROM attempts WHERE id=?", history[0].ID); err != nil {
			return next, err
		}
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return next, err
	}
	next.ID = id.String()
	if _, err := tx.Exec("INSERT INTO attempts(id,language,english,focus,reason) VALUES(?,?,?,?,?)",
		next.ID, next.Language, next.English, next.Focus, next.Reason); err != nil {
		return next, err
	}
	return next, tx.Commit()
}

func (a *app) gradeAttempt(attempt *practice.Attempt, action, answer string) error {
	if action == "check" && attempt.Answer == "" && answer != "" {
		if _, err := a.db.Exec(`UPDATE attempts SET answer=?,
			translated_at=COALESCE(translated_at, CURRENT_TIMESTAMP) WHERE id=?`, answer, attempt.ID); err != nil {
			return err
		}
		attempt.Answer = answer
	}
	if attempt.Answer == "" {
		return nil
	}
	graded, err := gradeAnswer(*attempt, a.complete)
	if err != nil {
		// Render the saved answer so the learner can retry.
		attempt.Feedback = err.Error()
		return nil
	}
	_, err = a.db.Exec("UPDATE attempts SET verdict=?,suggestion=?,feedback=?,topic=?,used=? WHERE id=?",
		graded.Verdict, graded.Suggestion, graded.Feedback, graded.Topic, graded.Used, attempt.ID)
	if err != nil {
		return err
	}
	*attempt = graded
	return nil
}
