package dto

type CreateCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"omitempty,max=500"`
	Status      uint32 `json:"status" validate:"required"`
}
