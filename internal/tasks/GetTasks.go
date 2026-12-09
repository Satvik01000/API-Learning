package tasks

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

var taskList = []Task{
	{Id: 1, Title: "First Task", Description: "Do something", Status: false},
	{Id: 2, Title: "Second Task", Description: "Do something else", Status: true},
}


func GetTask (w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)

	err := encoder.Encode(taskList)
	if err != nil {
		slog.Error("Error fetching the taskList", "The error is : ", err)
		http.Error(w, "Resource not found", 404)
		return
	}
}