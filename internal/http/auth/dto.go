package auth

import "github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/user"

type LoginRequest struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

type RegisterRequest struct {
	Name     string  `validate:"required,min=2,max=50"`
	Email    string  `validate:"required,email"`
	Password string  `validate:"required,min=6,max=50"`
	Phone    string  `validate:"required"`
	Address  *string `validate:"omitempty"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  *user.UserResponse
}
