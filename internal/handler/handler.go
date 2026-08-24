package handler

import (
	"context"
	"crudAPI/internal/dto"
	"crudAPI/internal/model"
	"crudAPI/internal/session"

	// "crudAPI/internal/service"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type dbinterface interface {
	UserCreation(ctx context.Context, req dto.CreateUser) (int, model.User, error)
	UserGetService(ctx context.Context) ([]model.User, error)
	UserGetServiceId(ctx context.Context, id int) (model.User, error)
	UserUpdateService(ctx context.Context, id int, req dto.UpdateUserRequest) error
	UserDeleteService(ctx context.Context, id int) error
	AccountSignup(ctx context.Context, req dto.SignupRequest) (model.Account, error)
	AccountGetByEmail(ctx context.Context, email string) (model.Account, error)
}

type sessioninterface interface {
	Create(ctx context.Context, accountID int, email, role string) (string, error)
	Get(ctx context.Context, id string) (session.Session, error)
	Delete(ctx context.Context, id string) error
	
}

type Handler struct {
	db       dbinterface
	sessions sessioninterface
}

func NewHandler(db dbinterface, sessions sessioninterface) *Handler {
	return &Handler{db: db, sessions: sessions}
}


func writeError(w http.ResponseWriter, msg string,status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (h *Handler) GetUsers(w http.ResponseWriter,r *http.Request) {


	snapshot,err := h.db.UserGetService(r.Context())
	if err!=nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(snapshot); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		// writeError(w, "failed to encode response", http.StatusInternalServerError)
		// imagine you're writing a frontend or another service that calls this API. Your code probably does response.json() (or json.Unmarshal in Go) on every response, expecting JSON either way. On a 404, that call will fail or throw, because the body isn't JSON — it's just a plain string. Now every caller has to know: "if status is 2xx, parse as JSON; if it's an error, treat the body as plain text instead." That's extra branching that a well-designed API shouldn't force on its clients.
		// The fix is to make error responses JSON too, so the shape is consistent everywhere.
		// so use writeError when you want to send error as json data
		return
	}

}

func (h *Handler) GetUserbyid(w http.ResponseWriter,r *http.Request) {

	idstr := r.PathValue("id")
	id,err:= strconv.Atoi(idstr)
	if err != nil{
		http.Error(w,"invalid user id",http.StatusBadRequest)
		return
	}

	tempuser , err := h.db.UserGetServiceId(r.Context(),id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if err!=nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(tempuser); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) CreateUsers(w http.ResponseWriter,r *http.Request){
	var req dto.CreateUser

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w,"invalid json data",http.StatusBadRequest)
		return
	}
	
	if strings.TrimSpace(req.Username) == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	if req.Age <= 0 {
		http.Error(w, "age must be greater than zero", http.StatusBadRequest)
		return
	}
	if len(req.Hobbies)<1{
		http.Error(w, "hobbies required", http.StatusBadRequest)
		return
	}
	

	id , tempuser , err := h.db.UserCreation(r.Context(),req)
	if err !=nil{
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location",fmt.Sprintf("/users/%v",id))
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(tempuser); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) UpdateUser(w http.ResponseWriter,r *http.Request){
	// i implemented patch not put , patch means replacing required fields , put means replacing all fields

	idstr := r.PathValue("id")
	id,err := strconv.Atoi(idstr);
	if err!=nil{
		http.Error(w,"invalid id",http.StatusBadRequest)
		return
	}
	
	var req dto.UpdateUserRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req);err!=nil{
		http.Error(w,"invalid json",http.StatusBadRequest)
		return
	}

	if req.Username!=nil {
		if strings.TrimSpace(*req.Username) == "" {
			http.Error(w, "username is required", http.StatusBadRequest)
			return
		}
	}
	if req.Age!=nil{
		if *req.Age <= 0 {
			http.Error(w, "age must be greater than zero", http.StatusBadRequest)
			return
		}
	
	}
	if req.Hobbies!=nil{
		if len(*req.Hobbies)<1{
			http.Error(w, "hobbies required", http.StatusBadRequest)
			return
		}
	}

	err = h.db.UserUpdateService(r.Context(),id,req)
	if err!=nil{
		if err.Error()=="user not found"{
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	text:= []byte("user updated")
	if _ , err := w.Write(text); err != nil{
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *Handler) DeleteUser(w http.ResponseWriter,r *http.Request){
	idstr := r.PathValue("id")
	id,err := strconv.Atoi(idstr);
	if err!=nil{
		http.Error(w,"invalid id",http.StatusBadRequest)
		return
	}

	err = h.db.UserDeleteService(r.Context(),id)
	if err!=nil{
		if err.Error()=="user not found"{
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
	
}

