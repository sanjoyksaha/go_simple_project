package category

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"simple-project/internal/category/dto"
	"simple-project/internal/helpers"
	"simple-project/internal/validation"
	"simple-project/internal/validators"

	"strconv"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type Handlers struct {
	service *Service
}

func NewCategoryHandlerOff(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CategoryLists(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetAll(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, err)
		return
	}
	if len(categories) == 0 {
		writeJSON(w, http.StatusOK, Response{
			Status:  0,
			Message: "NoDataFound",
			Data:    nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Status:  1,
		Message: "CategoryList",
		Data:    categories,
	})
	return
}

func (h *Handler) GetCategorys(w http.ResponseWriter, r *http.Request) {
	idstr := r.PathValue("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{
			Status:  0,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	category, err := h.service.GetByID(r.Context(), uint64(id))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, Response{
			Status:  0,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, Response{
		Status:  1,
		Message: "Category",
		Data:    category,
	})
	return
}

func (h *Handler) CreateCategorys(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCategoryRequest

	// Decode JSON
	//if err := helpers.ParseJson(w, r, &req); err != nil {
	//	fmt.Println("Invalid request body", err)
	//	//http.Error(w, "Invalid request body", http.StatusBadRequest)
	//	w.Header().Set("Content-Type", "application/json")
	//	http.Error(w, err.Error(), http.StatusBadRequest)
	//	return
	//}
	// Decode JSON & Validate JSON data
	err := helpers.ParseJson(w, r, &req)
	fmt.Println("er", err)
	if err != nil {
		var typeErr *json.UnmarshalTypeError
		fmt.Println("typeErr", typeErr)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if errors.Is(err, io.EOF) {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":  0,
				"message": "Validation Error",
				"errors": map[string]string{
					"body": "Request body is required",
				},
			})
			return
		}
		if errors.As(err, &typeErr) {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":  0,
				"message": "Invalid request body",
				"errors": map[string]string{
					typeErr.Field: fmt.Sprintf(
						"Expected %s but received %s",
						typeErr.Type,
						typeErr.Value,
					),
				},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  0,
			"message": "Invalid request body",
			"errors": map[string]string{
				//"body": err.Error(),
				"body": "Invalid json format",
			},
		})
		return
	}

	// Validate Request
	if err := validators.ValidateStruct(req); err != nil {
		errors := validators.FormatValidationErrors(err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  0,
			"message": "Validation Error",
			//"errors":  err.Error(),
			"errors": errors,
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  1,
		"message": "Category Created",
		"data":    req,
	})
}

func (h *Handler) CreateCategoryV1(c *gin.Context) {
	var req dto.CreateCategoryRequest

	if err := validation.Validate(c, &req); err != nil {
		respondBadRequest(c, err.Message, err.Details)
		return
	}
	data := Category{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
	}

	_, err := h.service.CreateCategory(c.Request.Context(), data)
	if err != nil {
		respondBadRequest(c, "Failed to create category", err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  1,
		"message": "Category Created",
	})
}

func respondBadRequest(c *gin.Context, message string, details any) {
	c.JSON(http.StatusBadRequest, gin.H{
		"status":  0,
		"message": message,
		"errors":  details,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
