package handler

import (
	"crudAPI/internal/dto"
	"crudAPI/internal/middleware"
	"crudAPI/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionTTL = 24 * time.Hour

func setSessionCookie(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // false only for local http testing
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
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

	sessionID, err := h.sessions.Create(r.Context(), acc.ID, acc.Email, acc.Role)
	if err != nil {
		writeError(w, "failed to create session", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, sessionID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(acc)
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

	sessionID, err := h.sessions.Create(r.Context(), acc.ID, acc.Email, acc.Role)
	if err != nil {
		writeError(w, "failed to create session", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, sessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(acc)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// guaranteed present and valid — this route sits behind middleware.Authentication
	cookie, _ := r.Cookie(middleware.SessionCookieName)
	h.sessions.Delete(r.Context(), cookie.Value)
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	sess, ok := middleware.SessionFromContext(r.Context())
	if !ok {
		writeError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"accountId": sess.AccountID,
		"email":     sess.Email,
		"role":      sess.Role,
	})
}