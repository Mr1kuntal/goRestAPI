package router

import (
	"net/http"
	"crudAPI/internal/handler"
)



func Router(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users",h.GetUsers)
	mux.HandleFunc("GET /users/{id}",h.GetUserbyid)
	mux.HandleFunc("POST /users",h.CreateUsers)
	mux.HandleFunc("PATCH /users/{id}", h.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", h.DeleteUser)

	return mux
}



