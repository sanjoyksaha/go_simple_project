package category

import (
	"context"
	"simple-project/internal/category/dto"
)

type Service struct {
	repository *Repository
}

func NewCategoryService(repository *Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetAll(ctx context.Context) ([]dto.CategoryListResponse, error) {
	return s.repository.FindAll(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, category Category) error {
	return s.repository.Create(ctx, category)
}

func (s *Service) GetByID(ctx context.Context, id uint64) (dto.CategoryResponse, error) {
	return s.repository.FindById(ctx, id)
}
