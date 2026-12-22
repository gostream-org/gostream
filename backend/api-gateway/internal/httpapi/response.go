package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gostream-org/gostream/contracts/requestlog"
)

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write response", "request_id", w.Header().Get(requestlog.Header), "status", status)
	}
}

func Error(w http.ResponseWriter, status int) {
	JSON(w, status, map[string]string{"error": http.StatusText(status)})
}
