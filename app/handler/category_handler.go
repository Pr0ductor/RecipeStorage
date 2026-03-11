package handler

import (
	"egorov-recipe-storage/app/models"
	"egorov-recipe-storage/app/service"
	"egorov-recipe-storage/app/validation"
	"net/http"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// POST /api/categories
func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCategoryRequest
	if !ParseRequestBody(w, r, &req) {
		return
	}

	if err := validation.ValidateCreateCategoryRequest(&req); err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	category, err := h.categoryService.CreateCategory(r.Context(), req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusCreated, category)
}

// GET /api/categories/{id}
func (h *CategoryHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := h.categoryService.GetCategoryByID(r.Context(), id)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, category)
}

// PUT /api/categories/{id}
func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var req models.UpdateCategoryRequest
	if !ParseRequestBody(w, r, &req) {
		return
	}
	req.ID = id

	if err := validation.ValidateUpdateCategoryRequest(&req); err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	category, err := h.categoryService.UpdateCategory(r.Context(), req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, category)
}

// DELETE /api/categories/{id}
func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	err = h.categoryService.DeleteCategory(r.Context(), id)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET /api/categories
func (h *CategoryHandler) GetAllCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.GetAllCategories(r.Context())
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, categories)
}
