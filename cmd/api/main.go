package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("Server is running", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Unable to start the server", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}
}
