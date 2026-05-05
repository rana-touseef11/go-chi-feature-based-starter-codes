package user

import (
	"github.com/go-chi/chi/v5"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/middleware"
)

func Routes(r chi.Router, h *Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth)

			r.Get("/", h.GetAll)
			r.Get("/{id}", h.GetById)
			r.With(middleware.ValidateRequest[CreateUserRequest]()).Post("/", h.Create)
			r.With(middleware.ValidateRequest[UpdateUserRequest]()).Put("/{id}", h.Update)
			r.Delete("/{id}", h.Delete)
		})
	})
}
