package tasks

import (
	"net/http"
	"encoding/json"
	"log/slog"
	"strconv"
)

func GetTaskById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)

	idStr := r.PathValue("id")
	id, err1 := strconv.Atoi(idStr)
	if err1 != nil {
	    slog.Error("Unable to fetch requested ID", "The error is", err1)
		http.Error(w, "Invalid Id", 400)
	    return
	}

	var targetTask Task
	flag := false

	for i := 0; i < len(taskList); i+=1 {
		if taskList[i].Id == id {
			targetTask = taskList[i]
			flag = true
			break
		}
	}
	if flag == false {
		http.Error(w, "Resource not found", 404)
		return
	}

	err2 := encoder.Encode(targetTask)
	if err2 != nil {
		slog.Error("Unable to fetch the task", "The error is", err2)
		http.Error(w, "Internal server error", 500)
	}
}