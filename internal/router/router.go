package router

import (
	"crudAPI/internal/handler"
	"crudAPI/internal/middleware"
	"crudAPI/internal/session"
	"net/http"
)

func Router(h *handler.Handler, sm *session.Manager) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /users", middleware.Authentication(sm)(http.HandlerFunc(h.GetUsers)))
	mux.Handle("GET /users/{id}", middleware.Authentication(sm)(http.HandlerFunc(h.GetUserbyid)))
	mux.Handle("POST /users", middleware.Authentication(sm)(http.HandlerFunc(h.CreateUsers)))
	mux.Handle("PATCH /users/{id}", middleware.Authentication(sm)(middleware.Authorization(http.HandlerFunc(h.UpdateUser))))
	mux.Handle("DELETE /users/{id}", middleware.Authentication(sm)(middleware.Authorization(http.HandlerFunc(h.DeleteUser))))

	mux.HandleFunc("POST /auth/signup", h.Signup)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.Handle("POST /auth/logout", middleware.Authentication(sm)(http.HandlerFunc(h.Logout)))

	return mux
}