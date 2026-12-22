package user

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/gostream-org/gostream/user-service/internal/httpapi"
	"github.com/jackc/pgx/v5"
)

type Profile struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"displayName"`
}

func Me(db *sqlc.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id := auth.Current(ctx)
		key := sqlc.GetProfileByIdentityParams{Issuer: id.Issuer, Subject: id.Subject}
		profile, err := db.GetProfileByIdentity(ctx, key)
		if errors.Is(err, pgx.ErrNoRows) {
			name := strings.TrimSpace(id.Name)
			if name == "" {
				name = "GoStream user"
			}
			err = db.CreateProfile(ctx, sqlc.CreateProfileParams{Issuer: id.Issuer, Subject: id.Subject, DisplayName: name})
			if err == nil {
				profile, err = db.GetProfileByIdentity(ctx, key)
			}
		}
		if err != nil {
			httpapi.Error(w, 503)
			return
		}
		httpapi.JSON(w, 200, Profile{profile.ID, profile.DisplayName})
	}
}
