package main

import (
	"database/sql"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
)

func main() {
	db, err := sql.Open("sqlite", "practice.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	app, err := open(db)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", app))
}
