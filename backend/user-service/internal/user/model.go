package user

import "time"

type User struct {
	ID           int64     `json:"id"`
	DisplayName  string    `json:"displayName"`
	Email        string    `json:"email"`
	CreatedAt    time.Time `json:"createdAt"`
	PasswordHash string    `json:"-"`
}

type Session struct {
	Token     string
	ExpiresAt time.Time
}
