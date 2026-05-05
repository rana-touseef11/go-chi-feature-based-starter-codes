package user

import "github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/security"

func ToUserFromCreate(req *CreateUserRequest) *User {
	if req == nil {
		return nil
	}

	if req.Password != "" {
		hash, err := security.HashPassword(req.Password)
		if err == nil {
			req.Password = hash
		}
	}
	return &User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Phone:    req.Phone,
		Address:  req.Address,
	}
}

func UpdateUserFromDTO(req UpdateUserRequest) *User {
	u := &User{}

	if req.Name != nil {
		u.Name = *req.Name
	}
	if req.Email != nil {
		u.Email = *req.Email
	}
	if req.Phone != nil {
		u.Phone = *req.Phone
	}
	if req.Address != nil {
		u.Address = req.Address
	}

	return u
}

func ToUserResponse(u *User) *UserResponse {
	if u == nil {
		return nil
	}

	return &UserResponse{
		ID:        u.ID.String(),
		Name:      u.Name,
		Email:     u.Email,
		Phone:     u.Phone,
		Address:   u.Address,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
	}
}
