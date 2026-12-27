package main

import (
	"database/sql"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	db, err := sql.Open("sqlite", "practice.db")
	if err != nil {
		return err
	}
	defer db.Close()
	model := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
	if model == "" {
		model = defaultModel
	}
	app, err := open(db, strings.TrimSpace(os.Getenv("OPENAI_API_KEY")), model)
	if err != nil {
		return err
	}
	log.Println("http://metafrazo.localhost:8080")
	return http.ListenAndServe("127.0.0.1:8080", app)
}
