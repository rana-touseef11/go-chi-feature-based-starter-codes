package auth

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

// Login
// @Description  /auth/login
// @Tags         Auth
// @Param        payload  body  LoginRequest false " "
// @Router       /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	req, ok := middleware.GetBodyFromCTX[LoginRequest](r.Context())
	if !ok {
		http.Error(w, "Invalid Request payload", http.StatusBadRequest)
		return
	}

	token, data, err := h.service.Login(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	res := &AuthResponse{
		Token: token,
		User:  data,
	}
	response.WriteJson(w, http.StatusOK, res)
}

// Login
// @Description  /auth/login
// @Tags         Auth
// @Param        payload  body  RegisterRequest false " "
// @Router       /auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	req, ok := middleware.GetBodyFromCTX[RegisterRequest](r.Context())
	if !ok {
		http.Error(w, "Invalid Request payload", http.StatusBadRequest)
		return
	}

	token, data, err := h.service.Register(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	res := &AuthResponse{
		Token: token,
		User:  data,
	}
	response.WriteJson(w, http.StatusCreated, res)
}
