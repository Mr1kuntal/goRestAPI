package middleware

import (
	"context"
	"crudAPI/internal/session"
	"encoding/json"
	"net/http"
)

// type contextKey string

const sessionContextKey contextKey = "session"

const SessionCookieName = "session_id"

type sessionGetter interface {
	Get(ctx context.Context, id string) (session.Session, error)
}

func Authentication(sm sessionGetter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err != nil {
				writeStatus(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			sess, err := sm.Get(r.Context(), cookie.Value)
			if err != nil {
				writeStatus(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx := context.WithValue(r.Context(), sessionContextKey, sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Authorization must run after Authentication has populated the context —
// it does not touch the session store itself, only what's already in context.
func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := SessionFromContext(r.Context())
		if !ok || sess.Role != "admin" {
			writeStatus(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func SessionFromContext(ctx context.Context) (session.Session, bool) {
	sess, ok := ctx.Value(sessionContextKey).(session.Session)
	return sess, ok
}

func writeStatus(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}