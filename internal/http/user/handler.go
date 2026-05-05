package user

import (
	"net/http"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/middleware"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/response"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		service: s,
	}
}

// GetAll
// @Description  /users
// @Tags         Users
// @Security     BearerAuth
// @Router       /users [get]
func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.WriteJson(w, http.StatusOK, data)
}

// Create
// @Description  /users
// @Tags         Users
// @Security     BearerAuth
// @Param        payload  body  CreateUserRequest false " "
// @Router       /users [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, ok := middleware.GetBodyFromCTX[CreateUserRequest](r.Context())
	if !ok {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	data, err := h.service.Create(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.WriteJson(w, http.StatusCreated, *data)
}

// GetByID
// @Description  /users/{id}
// @Tags         Users
// @Security     BearerAuth
// @Param        id   path      string  true  "User ID"
// @Router       /users/{id} [get]
func (h *Handler) GetById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, err := h.service.GetById(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.WriteJson(w, http.StatusOK, *data)
}

// Update
// @Description  /users/{id}
// @Tags         Users
// @Security     BearerAuth
// @Param        id   path      string  true  "User ID"
// @Param        payload  body  UpdateUserRequest false " "
// @Router       /users/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	req, ok := middleware.GetBodyFromCTX[UpdateUserRequest](r.Context())
	if !ok {
		http.Error(w, "Invalid Request payload", http.StatusBadRequest)
		return
	}

	err := h.service.Update(r.Context(), id, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.WriteJson(w, http.StatusOK, "Updated")
}

// Delete
// @Description  /users/{id}
// @Tags         Users
// @Security     BearerAuth
// @Param        id   path      string  true  "User ID"
// @Router       /users/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.service.Delete(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response.WriteJson(w, http.StatusOK, "Deleted")
}
