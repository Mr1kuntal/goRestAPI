package handler

import (
	"crudAPI/internal/dto"
	"errors"
	"crudAPI/internal/service"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(data *sql.DB) *Handler {
	return &Handler{
		db : data,
	}
}


func writeError(w http.ResponseWriter, msg string,status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (h *Handler) GetUsers(w http.ResponseWriter,r *http.Request) {


	snapshot,err := service.UserGetService(r.Context(),h.db)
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

	tempuser , err := service.UserGetServiceId(r.Context(),h.db,id)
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
	

	id , tempuser , err := service.UserCreation(r.Context(),h.db,req)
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

	err = service.UserUpdateService(r.Context(),h.db,id,req)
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

	err = service.UserDeleteService(r.Context(),h.db,id)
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