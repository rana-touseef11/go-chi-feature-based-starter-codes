package auth

import (
	"context"
	"errors"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/user"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/security"
)

type Service struct {
	repo *Repo
}

func NewService(r *Repo) *Service {
	return &Service{
		repo: r,
	}
}

func (s *Service) Login(ctx context.Context, req *LoginRequest) (string, *user.UserResponse, error) {
	data, err := s.repo.Login(ctx, req.Email)
	if err != nil {
		return "", nil, err
	}
	isValid := security.CheckPassword(req.Password, data.Password)
	if !isValid {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := security.BearerAuthMonth(data.ID.String())
	if err != nil {
		return "", nil, err
	}

	return token, user.ToUserResponse(data), nil
}

func (s *Service) Register(ctx context.Context, req *RegisterRequest) (string, *user.UserResponse, error) {
	u := ToUserFromRegister(req)

	data, err := s.repo.Register(ctx, u)
	if err != nil {
		return "", nil, err
	}

	token, err := security.BearerAuthMonth(data.ID.String())
	if err != nil {
		return "", nil, err
	}

	return token, user.ToUserResponse(data), nil
}
