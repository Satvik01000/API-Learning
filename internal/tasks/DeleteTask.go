package tasks

import (
	"log/slog"
	"net/http"
	"strconv"
)

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		slog.Error("Invalid task ID", "error", err)
		http.Error(w, "Invalid Id", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		slog.Error("Failed to delete task", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		slog.Error("Failed to check deleted rows", "error", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		http.Error(w, "Resource not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
