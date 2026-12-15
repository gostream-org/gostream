package middleware

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gostream-org/gostream/user-service/internal/user"
)

type bucket struct {
	count int
	reset time.Time
}
type Limiter struct {
	mu         sync.Mutex
	buckets    map[string]bucket
	limit      int
	window     time.Duration
	trustProxy bool
	nextSweep  time.Time
}

func NewLimiter(limit int, window time.Duration, trustProxy bool) *Limiter {
	return &Limiter{buckets: map[string]bucket{}, limit: limit, window: window, trustProxy: trustProxy}
}
func (l *Limiter) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if l.trustProxy {
			if realIP := r.Header.Get("X-Real-IP"); net.ParseIP(realIP) != nil {
				ip = realIP
			}
		}
		now := time.Now()
		l.mu.Lock()
		if !now.Before(l.nextSweep) {
			for key, b := range l.buckets {
				if !now.Before(b.reset) {
					delete(l.buckets, key)
				}
			}
			l.nextSweep = now.Add(l.window)
		}
		b := l.buckets[ip]
		if !now.Before(b.reset) {
			b = bucket{reset: now.Add(l.window)}
		}
		allowed := b.count < l.limit && (b.count > 0 || len(l.buckets) < 10000)
		if allowed {
			b.count++
			l.buckets[ip] = b
		}
		l.mu.Unlock()
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(time.Until(b.reset).Seconds())+1)))
			user.JSON(w, 429, user.ErrorResponse{Error: "Too many attempts. Please try again later."})
			return
		}
		next.ServeHTTP(w, r)
	})
}
