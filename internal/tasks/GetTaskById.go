package tasks

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

func (h *TaskHandler) GetTaskById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		slog.Error("Unable to fetch requested ID", "error", err)
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	var targetTask Task
	err = h.db.QueryRow(
		"SELECT id, title, description, status FROM tasks WHERE id = ?",
		id,
	).Scan(&targetTask.Id, &targetTask.Title, &targetTask.Description, &targetTask.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Resource not found", http.StatusNotFound)
			return
		}
		slog.Error("Unable to fetch the task", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(targetTask); err != nil {
		slog.Error("Unable to encode the task", "error", err)
	}
}
