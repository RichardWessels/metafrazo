package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("sqlite", "practice.db")
	if err != nil {
		return err
	}
	defer db.Close()
	app, err := open(db)
	if err != nil {
		return err
	}
	log.Println("http://localhost:8080")
	return http.ListenAndServe("127.0.0.1:8080", app)
}
