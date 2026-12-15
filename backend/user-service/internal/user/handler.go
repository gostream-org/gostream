package user

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"
)

const CookieName = "gostream_session"

type Handler struct {
	service *Service
	secure  bool
}

func NewHandler(service *Service, secure bool) *Handler { return &Handler{service, secure} }
func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func Fail(w http.ResponseWriter, err error) {
	var validation *ValidationError
	switch {
	case errors.As(err, &validation):
		JSON(w, 400, ErrorResponse{Error: validation.Error(), Fields: validation.Fields})
	case errors.Is(err, ErrEmailTaken):
		JSON(w, 409, ErrorResponse{Error: err.Error(), Fields: map[string]string{"email": err.Error()}})
	case errors.Is(err, ErrCredentials), errors.Is(err, ErrUnauthorized):
		JSON(w, 401, ErrorResponse{Error: err.Error()})
	default:
		slog.Error("request failed", "error", err)
		JSON(w, 500, ErrorResponse{Error: "Something went wrong. Please try again."})
	}
}
func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		JSON(w, 415, ErrorResponse{Error: "Content-Type must be application/json."})
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		JSON(w, 400, ErrorResponse{Error: "Invalid JSON request."})
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		JSON(w, 400, ErrorResponse{Error: "Only one JSON object is allowed."})
		return false
	}
	return true
}
func (h *Handler) setCookie(w http.ResponseWriter, s Session) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: s.Token, Path: "/", HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode, Expires: s.ExpiresAt, MaxAge: int(time.Until(s.ExpiresAt).Seconds())})
}
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in RegisterRequest
	if !decode(w, r, &in) {
		return
	}
	u, s, err := h.service.Register(r.Context(), in)
	if err != nil {
		Fail(w, err)
		return
	}
	h.setCookie(w, s)
	JSON(w, 201, Response{u})
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in LoginRequest
	if !decode(w, r, &in) {
		return
	}
	u, s, err := h.service.Login(r.Context(), in)
	if err != nil {
		Fail(w, err)
		return
	}
	h.setCookie(w, s)
	JSON(w, 200, Response{u})
}
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var in struct{}
	if !decode(w, r, &in) {
		return
	}
	cookie, err := r.Cookie(CookieName)
	if err == nil {
		if err = h.service.Logout(r.Context(), cookie.Value); err != nil {
			Fail(w, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0)})
	w.WriteHeader(http.StatusNoContent)
}
