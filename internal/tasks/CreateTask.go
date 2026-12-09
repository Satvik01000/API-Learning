package tasks

import (
	"encoding/json"
	"net/http"
	"log/slog"
)

func CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newTask Task
	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		slog.Error("Invalid request body", "error", err)
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	newTask.Id = len(taskList) + 1
	taskList = append(taskList, newTask)
	
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(newTask)
	if err != nil {
		slog.Error("Failed to encode response", "error", err)
	}

}