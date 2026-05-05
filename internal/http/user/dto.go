package user

import (
	"time"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/constant"
)

type CreateUserRequest struct {
	Name     string  `validate:"required,min=2,max=50"`
	Email    string  `validate:"required,email"`
	Password string  `validate:"required,min=6,max=50"`
	Phone    string  `validate:"required"`
	Address  *string `validate:"omitempty"`
}

type UpdateUserRequest struct {
	Name    *string `validate:"required,omitempty,min=2,max=50"`
	Email   *string `validate:"required,omitempty,email"`
	Phone   *string `validate:"required,omitempty"`
	Address *string `validate:"omitempty"`
	// Status   *constant.UserStatus `json:"status,omitempty" validate:"omitempty,oneof=active inactive banned"`

	// ID string `query:"id" validate:"required,uuid"`
}

type UserResponse struct {
	ID string `json:"id"`

	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`

	Address *string              `json:"address,omitempty"`
	Status  *constant.UserStatus `json:"status,omitempty"`

	CreatedAt *time.Time `json:"created_at,omitempty"`
}
