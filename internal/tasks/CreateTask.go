package tasks

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var newTask Task
	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		slog.Error("Invalid request body", "error", err)
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(newTask.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(
		"INSERT INTO tasks (title, description, status) VALUES (?, ?, ?)",
		newTask.Title,
		newTask.Description,
		newTask.Status,
	)
	if err != nil {
		slog.Error("Failed to insert task", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		slog.Error("Failed to get inserted task ID", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	newTask.Id = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(newTask)
	if err != nil {
		slog.Error("Failed to encode response", "error", err)
	}
}