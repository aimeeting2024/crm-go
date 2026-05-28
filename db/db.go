package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() {
	home, _ := os.UserHomeDir()
	dbDir := filepath.Join(home, ".crm-go")
	os.MkdirAll(dbDir, 0755)
	dbPath := filepath.Join(dbDir, "crm.db")

	var err error
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	DB.SetMaxOpenConns(1) // SQLite only supports one writer
	DB.Exec("PRAGMA foreign_keys = ON")
	DB.Exec("PRAGMA journal_mode = WAL")

	runMigrations()
	log.Printf("Database initialized at %s", dbPath)
}
