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

func (s *Service) CreateCategory(ctx context.Context, category Category) (int, error) {
	insertedID, err := s.repository.Create(ctx, category)
	if insertedID > 0 {
		return insertedID, nil
	}
	return 0, err
}

func (s *Service) GetByID(ctx context.Context, id uint64) (dto.CategoryResponse, error) {
	return s.repository.FindById(ctx, id)
}
