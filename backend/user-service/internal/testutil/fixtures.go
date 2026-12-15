package testutil

import (
	"context"
	"sync"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/user"
)

type MemoryRepository struct {
	mu       sync.Mutex
	Users    map[string]user.User
	Sessions map[string]StoredSession
}
type StoredSession struct {
	User    user.User
	Expires time.Time
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{Users: map[string]user.User{}, Sessions: map[string]StoredSession{}}
}
func (r *MemoryRepository) CreateAccount(_ context.Context, u user.User, hash []byte, expires time.Time) (user.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Users[u.Email]; ok {
		return user.User{}, user.ErrEmailTaken
	}
	u.ID = int64(len(r.Users) + 1)
	u.CreatedAt = time.Now().UTC()
	r.Users[u.Email] = u
	r.Sessions[string(hash)] = StoredSession{u, expires}
	return u, nil
}
func (r *MemoryRepository) ByEmail(_ context.Context, email string) (user.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.Users[email]
	if !ok {
		return u, user.ErrCredentials
	}
	return u, nil
}
func (r *MemoryRepository) CreateSession(_ context.Context, id int64, hash []byte, expires time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.Users {
		if u.ID == id {
			r.Sessions[string(hash)] = StoredSession{u, expires}
			return nil
		}
	}
	return user.ErrUnauthorized
}
func (r *MemoryRepository) BySession(_ context.Context, hash []byte) (user.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.Sessions[string(hash)]
	if !ok || !time.Now().Before(s.Expires) {
		return user.User{}, user.ErrUnauthorized
	}
	return s.User, nil
}
func (r *MemoryRepository) DeleteSession(_ context.Context, hash []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Sessions, string(hash))
	return nil
}

type Healthy struct{}

func (Healthy) Ping(context.Context) error { return nil }
