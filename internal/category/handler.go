package category

import (
	"net/http"
	"simple-project/internal/category/dto"
	"simple-project/internal/validation"
	"strconv"

	"github.com/gin-gonic/gin"
)


type Handler struct {
	service *Service
}

func NewCategoryHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CategoryList(c *gin.Context) {
	categories, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(categories) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  0,
			"message": "NoDataFound",
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  1,
		"message": "CategoryList",
		"data":    categories,
	})
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var request dto.CreateCategoryRequest
	if err := validation.Validate(c, &request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  0,
			"message": err.Message,
			"data":    err.Details,
		})
		return
	}

	category := Category{
		Name:        request.Name,
		Description: request.Description,
		Status:      request.Status,
	}

	insertedID, err := h.service.CreateCategory(c.Request.Context(), category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  0,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  1,
		"message": "CategoryCreated",
		"data":    map[string]int{"id": insertedID},
	})
}

func (h *Handler) GetCategory(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  0,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	category, err := h.service.GetByID(c.Request.Context(), uint64(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  0,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  1,
		"message": "CategoryDetails",
		"data":    category,
	})
}	