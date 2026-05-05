package auth

import (
	"github.com/go-chi/chi/v5"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/middleware"
)

func Routes(r chi.Router, h *Handler) {
	r.Route("/auth", func(r chi.Router) {
		r.With(middleware.ValidateRequest[LoginRequest]()).Post("/login", h.Login)
		r.With(middleware.ValidateRequest[RegisterRequest]()).Post("/register", h.Register)
	})
}
