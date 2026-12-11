package middleware

import (
	"context"
	"crudAPI/internal/token"
	"encoding/json"
	"errors"
	"net/http"
)

const claimsContextKey contextKey = "claims"
const accessCookieName = "access_token"

// accessTokenParser is the slice of token.Manager this middleware needs —
// depending on an interface (not the concrete *token.Manager) keeps it
// swappable/testable, same reasoning as the old sessionGetter interface.
type accessTokenParser interface {
	ParseAccessToken(tokenString string) (*token.Claims, error)
}

// Authentication validates the HttpOnly access-token cookie and stores the
// parsed claims in the request context for downstream handlers.
func Authentication(tm accessTokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(accessCookieName)
			if err != nil || cookie.Value == "" {
				writeStatus(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			claims, err := tm.ParseAccessToken(cookie.Value)
			if err != nil {
				if errors.Is(err, token.ErrInvalidToken) {
					writeStatus(w, http.StatusUnauthorized, "unauthorized")
					return
				}
				writeStatus(w, http.StatusInternalServerError, "authentication error")
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Authorization must run after Authentication has populated the context —
// it only reads what's already there, it never touches the token store.
func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFromContext(r.Context())
		if !ok || claims.Role != "admin" {
			writeStatus(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ClaimsFromContext retrieves the claims injected by Authentication.
func ClaimsFromContext(ctx context.Context) (*token.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*token.Claims)
	return claims, ok
}

func writeStatus(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
