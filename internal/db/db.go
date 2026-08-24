package db

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	schema = `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(128) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX IF NOT EXISTS scheduler_date ON scheduler (date); `
	mainDir = "go-13sprint"
)

type Store struct {
	DB *sql.DB
}

func New(fileName string) *Store {
	curDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	dbFile := filepath.Join(filepath.Dir(curDir), mainDir, fileName)
	envFile := os.Getenv("TODO_DBFILE")
	if envFile != "" {
		dbFile = envFile
	}

	store := &Store{}

	_, err = os.Stat(dbFile)
	if errors.Is(err, os.ErrNotExist) {
		log.Printf("Файл %s не найден %v", fileName, err)

		db, err := sql.Open("sqlite", fileName)
		if err != nil {
			log.Fatal(err)
		}

		_, err = db.Exec(schema)
		if err != nil {
			log.Fatal(err)
		}
		store.DB = db

		return store
	}

	db, err := sql.Open("sqlite", fileName)
	if err != nil {
		log.Fatal(err)
	}
	store.DB = db

	return store
}
