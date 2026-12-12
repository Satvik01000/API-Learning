package tasks

import (
	"database/sql"
)

type TaskHandler struct{
	db *sql.DB
}

func NewTaskHandler (db *sql.DB) *TaskHandler {
	return &TaskHandler{db:db}
}