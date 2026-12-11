package handler

import (
	"crudAPI/internal/dto"
	"crudAPI/internal/middleware"
	"crudAPI/internal/model"
	"crudAPI/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	accessCookieName  = "access_token"
	refreshCookieName = "refresh_token"
)

// refreshCookiePath scopes the cookie so the browser only ever sends it to
// auth endpoints, not to every request in the app.
const refreshCookiePath = "/auth"

// refreshCookieMaxAge must stay in sync with the TTL passed to
// refreshtoken.NewManager in cmd/server/main.go.
const refreshCookieMaxAge = 30 * 24 * time.Hour

func cookieSecure() bool {
	return strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true") || strings.EqualFold(os.Getenv("APP_ENV"), "production")
}

func cookieSameSite() http.SameSite {
	switch strings.ToLower(os.Getenv("COOKIE_SAME_SITE")) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

func setAccessCookie(w http.ResponseWriter, tok string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name:     accessCookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: cookieSameSite(),
		MaxAge:   maxAge,
		Expires:  expiresAt},
	)
}

func clearAccessCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     accessCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: cookieSameSite(),
		MaxAge:   -1,
		Expires:  time.Unix(1, 0)},
	)
}

func setRefreshCookieWithPolicy(w http.ResponseWriter, tok string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    tok,
		Path:     refreshCookiePath,
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: cookieSameSite(),
		MaxAge:   int(refreshCookieMaxAge.Seconds()),
		Expires:  time.Now().Add(refreshCookieMaxAge)},
	)
}

func clearRefreshCookieWithPolicy(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: cookieSameSite(),
		MaxAge:   -1,
		Expires:  time.Unix(1, 0)},
	)
}

// func setRefreshCookie(w http.ResponseWriter, tok string) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:     refreshCookieName,
// 		Value:    tok,
// 		Path:     refreshCookiePath,
// 		HttpOnly: true,
// 		Secure:   false, // false only for local http testing — flip true in production
// 		SameSite: http.SameSiteLaxMode,
// 		MaxAge:   int(refreshCookieMaxAge.Seconds()),
// 	})
// }

// func clearRefreshCookie(w http.ResponseWriter) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:     refreshCookieName,
// 		Value:    "",
// 		Path:     refreshCookiePath,
// 		HttpOnly: true,
// 		Secure:   false,
// 		SameSite: http.SameSiteLaxMode,
// 		MaxAge:   -1,
// 	})
// }

type authResponse struct {
	Account   model.Account `json:"account"`
	ExpiresAt time.Time     `json:"expires_at"`
}

// issueAuthResponse mints an access token + refresh token for acc, sets the
// refresh cookie, and writes the JSON body. Token generation happens before
// anything is written to w, so callers can still writeError on failure.
func (h *Handler) issueAuthResponse(w http.ResponseWriter, r *http.Request, acc model.Account, status int) error {
	accessToken, expiresAt, err := h.tokens.GenerateAccessToken(acc.ID, acc.Email, acc.Role)
	if err != nil {
		return err
	}

	refreshToken, err := h.refreshTokens.Create(r.Context(), acc.ID)
	if err != nil {
		return err
	}

	setAccessCookie(w, accessToken, expiresAt)
	setRefreshCookieWithPolicy(w, refreshToken)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(authResponse{
		Account:   acc,
		ExpiresAt: expiresAt,
	})
	return nil
}

func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req dto.SignupRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, "invalid json data", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		writeError(w, "password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	acc, err := h.db.AccountSignup(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			writeError(w, "email already registered", http.StatusConflict)
			return
		}
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := h.issueAuthResponse(w, r, acc, http.StatusCreated); err != nil {
		writeError(w, "failed to issue tokens", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, "invalid json data", http.StatusBadRequest)
		return
	}

	acc, err := h.db.AccountGetByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(req.Password)); err != nil {
		writeError(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	if err := h.issueAuthResponse(w, r, acc, http.StatusOK); err != nil {
		writeError(w, "failed to issue tokens", http.StatusInternalServerError)
		return
	}
}

// Refresh redeems the refresh-token cookie for a new access token, rotating
// the refresh token in the same call. Deliberately NOT behind the
// Authentication middleware — its whole job is to run after the access
// token has already expired.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, "missing refresh token", http.StatusUnauthorized)
		return
	}

	newRefreshToken, accountID, err := h.refreshTokens.Rotate(r.Context(), cookie.Value)
	if err != nil {
		clearAccessCookie(w)
		clearRefreshCookieWithPolicy(w)
		writeError(w, "session expired, please log in again", http.StatusUnauthorized)
		return
	}

	// Re-fetch the account rather than trust anything cached, so a role
	// change takes effect on this very refresh.
	acc, err := h.db.AccountGetByID(r.Context(), accountID)
	if err != nil {
		writeError(w, "failed to refresh session", http.StatusInternalServerError)
		return
	}

	accessToken, expiresAt, err := h.tokens.GenerateAccessToken(acc.ID, acc.Email, acc.Role)
	if err != nil {
		writeError(w, "failed to refresh session", http.StatusInternalServerError)
		return
	}

	setAccessCookie(w, accessToken, expiresAt)
	setRefreshCookieWithPolicy(w, newRefreshToken)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authResponse{
		Account:   acc,
		ExpiresAt: expiresAt,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil && cookie.Value != "" {
		// Best-effort: logout succeeds from the client's perspective even on
		// a transient DB error — the cookie clears either way, and the
		// token still expires on its own.
		_ = h.refreshTokens.Revoke(r.Context(), cookie.Value)
	}
	clearAccessCookie(w)
	clearRefreshCookieWithPolicy(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"accountId": claims.AccountID,
		"email":     claims.Email,
		"role":      claims.Role,
	})
}
