package user

import "context"

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetUser(ctx context.Context, id int) (User, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *Service) GetAllUsers(ctx context.Context) ([]User, error) {
	return s.repository.GetAll(ctx)
}

func (s *Service) CreateUser(ctx context.Context, user User) ([]User, error) {
	return s.repository.Create(ctx, user)
}
