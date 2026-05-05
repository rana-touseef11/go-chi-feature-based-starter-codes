package auth

import "github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/user"

func ToUserFromRegister(req *RegisterRequest) *user.User {
	return &user.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Phone:    req.Phone,
		Address:  req.Address,
	}
}
