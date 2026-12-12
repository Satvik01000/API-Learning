package tasks

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (h *TaskHandler) GetTask (w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)

	rows, err1 := h.db.Query("SELECT * FROM tasks")
	if err1 != nil {
		slog.Error("Internal server error", "The error is ", err1)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.Id, &task.Title, &task.Description, &task.Status); err != nil {
			return
		}
		tasks = append(tasks, task)
	}

	if rows.Err() != nil {
		return
	}

	err := encoder.Encode(tasks)
	if err != nil {
		slog.Error("Error fetching the taskList", "The error is : ", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}