package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aeprotsenko/procepss-avito/internal/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	r           chi.Router
	userService *service.UserService
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type DeleteUserRequest struct {
	ID int64 `json:"id"`
}
type contextKey string

const reqIDkey contextKey = "request_id"

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) Router() http.Handler {
	return h.r
}

func New(userService *service.UserService) *Handler {
	h := &Handler{
		r:           chi.NewRouter(),
		userService: userService,
	}

	h.r.Get("/health", h.health)
	h.r.Post("/users", h.createUser)
	h.r.Post("/deleteUser", h.deleteUser)

	return h
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	requestID := r.Header.Get("X-Request-ID")
	ctx := context.WithValue(r.Context(), reqIDkey, requestID)
	w.Header().Add("Content-Type", "application/json")
	fmt.Println(requestID)
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
		return
	}

	user, err := h.userService.CreateUser(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	requestID := r.Header.Get("X-Request-ID")
	ctx := context.WithValue(r.Context(), reqIDkey, requestID)
	w.Header().Add("Content-Type", "application/json")

	var req DeleteUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
	}

	err := h.userService.DeleteUser(ctx, req.ID)

	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	}

	w.WriteHeader(http.StatusOK)
}
