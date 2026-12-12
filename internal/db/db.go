package db

import (
	"database/sql"
	"log/slog"

	_ "modernc.org/sqlite"
)

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "tasks.db")
	if err != nil {
		slog.Error("Unable to open the database", "error", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		slog.Error("Unable to connect to the database", "error", err)
		db.Close()
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		status BOOLEAN NOT NULL DEFAULT FALSE
	)`

	if _, err := db.Exec(query); err != nil {
		slog.Error("Unable to create tasks table", "error", err)
		db.Close()
		return nil, err
	}

	return db, nil
}