package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/Satvik01000/API-Learning/internal/db"
	healthcheck "github.com/Satvik01000/API-Learning/internal/health-check"
	"github.com/Satvik01000/API-Learning/internal/tasks"
)

func main() {
	database, dbErr := db.InitDB()
	if dbErr != nil {
		slog.Error("Unable to start the DB", "error", dbErr)
		os.Exit(1)
	}
	defer database.Close()

	taskHandler := tasks.NewTaskHandler(database)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthcheck.HealthCheckService)
	mux.HandleFunc("GET /tasks", taskHandler.GetTask)
	mux.HandleFunc("POST /add-task", taskHandler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetTaskById)
	mux.HandleFunc("PUT /tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.DeleteTask)

	fmt.Println("Server is running on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		slog.Error("Unable to start the server", "error", err)
		os.Exit(1)
	}
}
