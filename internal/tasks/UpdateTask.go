package tasks

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		slog.Error("Invalid task ID", "error", err)
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	var updated Task
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		slog.Error("Invalid request body", "error", err)
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(updated.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(
		"UPDATE tasks SET title = ?, description = ?, status = ? WHERE id = ?",
		updated.Title,
		updated.Description,
		updated.Status,
		id,
	)
	if err != nil {
		slog.Error("Failed to update task", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		slog.Error("Failed to check updated rows", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		http.Error(w, "Resource not found", http.StatusNotFound)
		return
	}

	updated.Id = id
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updated); err != nil {
		slog.Error("Failed to encode response", "error", err)
	}
}
