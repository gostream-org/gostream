package user

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	userv1 "github.com/gostream-org/gostream/contracts/gen/user/v1"
	"github.com/gostream-org/gostream/contracts/requestlog"
	"github.com/gostream-org/gostream/user-service/internal/auth"
	"github.com/gostream-org/gostream/user-service/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	userv1.UnimplementedUserServiceServer
	db *sqlc.Queries
}

func NewServer(db *sqlc.Queries) *Server { return &Server{db: db} }

func (s *Server) GetMe(ctx context.Context, req *userv1.GetMeRequest) (*userv1.GetMeResponse, error) {
	id := auth.Current(ctx)
	key := sqlc.GetProfileByIdentityParams{Issuer: id.Issuer, Subject: id.Subject}
	operation := "profile.lookup"
	profile, err := s.db.GetProfileByIdentity(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		name := strings.TrimSpace(id.Name)
		if name == "" {
			name = "GoStream user"
		}
		operation = "profile.create"
		err = s.db.CreateProfile(ctx, sqlc.CreateProfileParams{Issuer: id.Issuer, Subject: id.Subject, DisplayName: name})
		if err == nil {
			operation = "profile.reload"
			profile, err = s.db.GetProfileByIdentity(ctx, key)
		}
	}
	if err != nil {
		requestlog.Failure(ctx, operation, err)
		return nil, profileError(ctx, err)
	}
	result := &userv1.GetMeResponse{PublicId: profile.PublicID, DisplayName: profile.DisplayName, Email: id.Email}
	if req.IncludeUploads {
		rows, err := s.db.ListUploads(ctx, profile.ID)
		if err != nil {
			requestlog.Failure(ctx, "uploads.list", err)
			return nil, profileError(ctx, err)
		}
		for _, row := range rows {
			result.Uploads = append(result.Uploads, &userv1.Upload{Id: row.ID, Title: row.Title})
		}
	}
	return result, nil
}

func (s *Server) UpdateDisplayName(ctx context.Context, req *userv1.UpdateDisplayNameRequest) (*userv1.UpdateDisplayNameResponse, error) {
	name := strings.TrimSpace(req.DisplayName)
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid display name")
	}
	id := auth.Current(ctx)
	saved, err := s.db.UpdateDisplayName(ctx, sqlc.UpdateDisplayNameParams{DisplayName: name, Issuer: id.Issuer, Subject: id.Subject})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "profile not found")
	}
	if err != nil {
		return nil, profileError(ctx, err)
	}
	return &userv1.UpdateDisplayNameResponse{DisplayName: saved}, nil
}

func profileError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return status.FromContextError(ctx.Err()).Err()
	}
	var pg *pgconn.PgError
	var conn *pgconn.ConnectError
	if errors.As(err, &conn) || pgconn.SafeToRetry(err) || pgconn.Timeout(err) ||
		(errors.As(err, &pg) && (strings.HasPrefix(pg.Code, "08") || strings.HasPrefix(pg.Code, "53") || strings.HasPrefix(pg.Code, "57P0"))) {
		return status.Error(codes.Unavailable, "database unavailable")
	}
	return status.Error(codes.Internal, "profile operation failed")
}
