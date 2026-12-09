package main
import (
	"fmt"
	"net/http"
	"log/slog"
	"os"
	"github.com/Satvik01000/API-Learning/internal/health-check"
	"github.com/Satvik01000/API-Learning/internal/tasks"
)


func main () {	
	fmt.Println("Server is 	running")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthcheck.HealthCheckService)
	mux.HandleFunc("GET /tasks", tasks.GetTask)
	mux.HandleFunc("POST /add-task", tasks.CreateTask)


	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		slog.Error("Unable to start the server", "The error is : ", err)
		os.Exit(1)
	}
}