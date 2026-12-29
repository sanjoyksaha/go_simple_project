package category

import (
	"context"
	"errors"
	"fmt"
	"simple-project/internal/category/dto"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewCategoryRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll(ctx context.Context) ([]dto.CategoryListResponse, error) {
	var categories []dto.CategoryListResponse

	query := `SELECT id, name, description, status, created_at FROM categories`
	err := r.db.SelectContext(ctx, &categories, query)
	fmt.Println(err)
	return categories, err
}

func (r *Repository) Create(ctx context.Context, category Category) (int, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO categories (name, description, status, created_at) VALUES (?, ?, ?, ?)`,
		category.Name, category.Description, category.Status, time.Now())
	if err != nil {
		return 0, err
	}

	insertedID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(insertedID), nil
}

func (r *Repository) FindById(ctx context.Context, id uint64) (dto.CategoryResponse, error) {
	category := dto.CategoryResponse{}
	query := `SELECT id, name, description, status, created_at FROM categories WHERE id = ?`
	err := r.db.GetContext(ctx, &category, query, id)
	if err != nil {
		fmt.Println(err)
		return category, errors.New("category not found")
	}
	return category, err
}
