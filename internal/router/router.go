package router

import (
	"crudAPI/internal/handler"
	"crudAPI/internal/middleware"
	"crudAPI/internal/token"
	"net/http"
)

func Router(h *handler.Handler, tm *token.Manager) *http.ServeMux {
	mux := http.NewServeMux()

	auth := middleware.Authentication(tm)

	mux.Handle("GET /users", auth(http.HandlerFunc(h.GetUsers)))
	mux.Handle("GET /users/{id}", auth(http.HandlerFunc(h.GetUserbyid)))
	mux.Handle("POST /users", auth(http.HandlerFunc(h.CreateUsers)))
	mux.Handle("PATCH /users/{id}", auth(middleware.Authorization(http.HandlerFunc(h.UpdateUser))))
	mux.Handle("DELETE /users/{id}", auth(middleware.Authorization(http.HandlerFunc(h.DeleteUser))))

	mux.HandleFunc("POST /auth/signup", h.Signup)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/refresh", h.Refresh) // no auth middleware — this IS how you recover from an expired access token
	// Logout relies on the refresh cookie so it still clears/revokes a session
	// after the short-lived access cookie has expired.
	mux.HandleFunc("POST /auth/logout", h.Logout)
	mux.Handle("GET /auth/me", auth(http.HandlerFunc(h.Me)))

	return mux
}
