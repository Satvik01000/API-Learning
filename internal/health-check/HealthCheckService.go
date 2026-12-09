package healthcheck

import (
	"net/http"
	"log/slog"
	"encoding/json"
)

func HealthCheckService (w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)

		status := "Server is in good health"
		test := HealthCheck{}
		test.Status = status
		
		err := encoder.Encode(test)
		if err != nil {
			slog.Error("Server is not in good health", " the error is : ", err)
			http.Error(w, "Internal server error", 500)
			return
		}
	}