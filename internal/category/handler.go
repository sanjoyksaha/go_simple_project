package category

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Response struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type Handler struct {
	service *Service
}

func NewCategoryHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CategoryList(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) GetCategory(w http.ResponseWriter, r *http.Request) {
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

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
