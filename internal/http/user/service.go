package user

import "context"

type Service struct {
	repo *Repo
}

func NewService(r *Repo) *Service {
	return &Service{
		repo: r,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]UserResponse, error) {
	data, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []UserResponse
	for _, u := range data {
		res = append(res, *ToUserResponse(&u))
	}

	return res, nil
}

func (s *Service) Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	user := ToUserFromCreate(req)

	u, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return ToUserResponse(u), nil
}

func (s *Service) GetById(ctx context.Context, id string) (*UserResponse, error) {
	data, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	return ToUserResponse(&data), nil
}

func (s *Service) Update(ctx context.Context, id string, req *UpdateUserRequest) error {
	u := UpdateUserFromDTO(*req)
	err := s.repo.Update(ctx, id, u)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
