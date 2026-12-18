package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/user"
)

type Pinger interface{ Ping(context.Context) error }

func Handler(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			user.JSON(w, 503, map[string]string{"status": "unavailable"})
			return
		}
		user.JSON(w, 200, map[string]string{"status": "ok"})
	}
}
