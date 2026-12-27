package main

import (
	"database/sql"
	"embed"
	"html/template"
	"metafrazo/practice"
	"net/http"
	"strconv"
	"sync"
)

//go:embed page.html assets/*
var files embed.FS
var views = template.Must(template.ParseFS(files, "page.html"))

type app struct {
	db       *sql.DB
	mu       sync.Mutex
	evaluate func(practice.Attempt) (practice.Attempt, error)
}
type page struct {
	Language string
	Current  practice.Attempt
	History  []practice.Attempt
	Count    int
	Review   bool
}

//go:embed schema.sql
var schema string

func open(db *sql.DB) (*app, error) {
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &app{db: db, evaluate: practice.Evaluate}, nil
}

func (a *app) attempts(language string) ([]practice.Attempt, error) {
	rows, err := a.db.Query(`SELECT id,date,language,english,focus,reason,answer,verdict,suggestion,feedback,topic,used FROM attempts WHERE language=? OR ?='' ORDER BY id DESC`, language, language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []practice.Attempt
	for rows.Next() {
		var x practice.Attempt
		if err := rows.Scan(&x.ID, &x.Date, &x.Language, &x.English, &x.Focus, &x.Reason, &x.Answer, &x.Verdict, &x.Suggestion, &x.Feedback, &x.Topic, &x.Used); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" && len(r.URL.Path) > 8 && r.URL.Path[:8] == "/assets/" {
		http.FileServerFS(files).ServeHTTP(w, r)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	if err := a.handle(w, r); err != nil {
		http.Error(w, "Could not save or load practice. Please reload.", 500)
	}
}

func (a *app) handle(w http.ResponseWriter, r *http.Request) error {
	p := page{}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/csv":
			return a.csv(w)
		case "/history":
			var err error
			p.History, err = a.attempts("")
			if err != nil {
				return err
			}
			p.Review = true
			return views.ExecuteTemplate(w, "page", p)
		case "/":
		default:
			http.NotFound(w, r)
			return nil
		}
	} else if r.Method != "POST" || r.URL.Path != "/practice" {
		http.NotFound(w, r)
		return nil
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return nil
	}
	lang := r.Form.Get("language")
	if r.PostForm.Get("action") == "" && (lang == "French" || lang == "German") {
		if _, err := a.db.Exec("UPDATE preferences SET language=? WHERE id=1", lang); err != nil {
			return err
		}
	} else if err := a.db.QueryRow("SELECT language FROM preferences WHERE id=1").Scan(&lang); err != nil {
		return err
	}
	p.Language = lang
	list, err := a.attempts(lang)
	if err != nil {
		return err
	}
	if len(list) > 0 {
		p.Current = list[0]
	}
	x := &p.Current
	action := r.PostForm.Get("action")
	id, _ := strconv.ParseInt(r.PostForm.Get("id"), 10, 64)
	if action != "" && (id != x.ID || r.PostForm.Get("language") != lang) {
		http.Error(w, "This attempt has changed. Reload to continue.", 409)
		return nil
	}
	if x.ID == 0 || (action == "next" && id == x.ID && x.Verdict != "") {
		next, err := practice.Generate(lang, list)
		if err != nil {
			return err
		}
		result, err := a.db.Exec("INSERT INTO attempts(language,english,focus,reason) VALUES(?,?,?,?)", lang, next.English, next.Focus, next.Reason)
		if err != nil {
			return err
		}
		next.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
		*x = next
		p.Count = len(list) + 1
	} else {
		p.Count = len(list)
		if id == x.ID && x.Verdict == "" {
			if action == "check" && x.Answer == "" && r.PostForm.Get("answer") != "" {
				x.Answer = r.PostForm.Get("answer")
				if _, err := a.db.Exec("UPDATE attempts SET answer=? WHERE id=?", x.Answer, id); err != nil {
					return err
				}
			}
			if x.Answer != "" && (action == "retry" || action == "check") {
				graded, err := a.evaluate(*x)
				if err == nil {
					if _, err := a.db.Exec("UPDATE attempts SET verdict=?,suggestion=?,feedback=?,topic=?,used=? WHERE id=?", graded.Verdict, graded.Suggestion, graded.Feedback, graded.Topic, graded.Used, id); err != nil {
						return err
					}
					*x = graded
				}
			}
		}
	}
	if r.Header.Get("X-Partial") == "true" {
		if (action == "check" || action == "retry") && id == x.ID {
			return views.ExecuteTemplate(w, "feedback", p)
		}
		return views.ExecuteTemplate(w, "practice", p)
	}
	if r.Method == "POST" {
		http.Redirect(w, r, "/", 303)
		return nil
	}
	return views.ExecuteTemplate(w, "page", p)
}
