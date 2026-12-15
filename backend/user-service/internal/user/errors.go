package user

import "errors"

var (
	ErrEmailTaken   = errors.New("An account with this email already exists.")
	ErrCredentials  = errors.New("Invalid email or password.")
	ErrUnauthorized = errors.New("Please sign in.")
)

type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "Please check the highlighted fields." }
