package middleware

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	RLmu        sync.Mutex
	RLrequests  int
	RLlimit     int
	RLwindow    time.Duration
	RLwindowEnd time.Time
}
func NewRatelimiter(limit int,dur time.Duration) *RateLimiter{
	return &RateLimiter{
		RLlimit: limit,
		RLwindow: dur,
	}
}
func (rl *RateLimiter) Allow() bool {
	rl.RLmu.Lock()
	defer rl.RLmu.Unlock()

	now := time.Now()

	if now.After(rl.RLwindowEnd) {
		rl.RLrequests = 0
		rl.RLwindowEnd = now.Add(rl.RLwindow)
	}

	if rl.RLrequests >= rl.RLlimit {
		return false
	}

	rl.RLrequests++

	return true
}


func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if !rl.Allow() {
				http.Error(
					w,
					"too many requests",
					http.StatusTooManyRequests,
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}