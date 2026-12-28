package dto

//type CreateCategoryRequest struct {
//	Name        string `json:"name" validate:"required"`
//	Description string `json:"description" validate:"omitempty,max=500"`
//	Status      uint32 `json:"status" validate:"required"`
//}

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"omitempty,max=500"`
	Status      uint32 `json:"status" binding:"required"`
}
