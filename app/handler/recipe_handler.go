package handler

import (
	"egorov-recipe-storage/app/models"
	"egorov-recipe-storage/app/service"
	"egorov-recipe-storage/app/validation"
	"encoding/json"
	"net/http"
	"strconv"
)

type RecipeHandler struct {
	recipeService *service.RecipeService
}

func NewRecipeHandler(recipeService *service.RecipeService) *RecipeHandler {
	return &RecipeHandler{recipeService: recipeService}
}

// GET /api/recipes/{id}
func (h *RecipeHandler) GetRecipe(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid recipe ID")
		return
	}

	recipe, err := h.recipeService.GetRecipeByID(r.Context(), id)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, recipe)
}

// POST /api/recipes
func (h *RecipeHandler) CreateRecipe(w http.ResponseWriter, r *http.Request) {
	var req models.CreateRecipeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "Неверный JSON")
		return
	}

	if err := validation.ValidateRecipeRequest(&req); err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.recipeService.CreateRecipe(r.Context(), &req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusCreated, map[string]int{"id": id})
}

// PUT /api/recipes/{id}
func (h *RecipeHandler) UpdateRecipe(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Неверный ID рецепта")
		return
	}

	var req models.UpdateRecipeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "Неверный JSON")
		return
	}

	req.ID = id

	if err := validation.ValidateRecipeRequest(&req); err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.recipeService.UpdateRecipe(r.Context(), &req)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/recipes/{id}
func (h *RecipeHandler) DeleteRecipe(w http.ResponseWriter, r *http.Request) {
	id, err := GetIDFromURL(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid recipe ID")
		return
	}

	if err := h.recipeService.DeleteRecipe(r.Context(), id); err != nil {
		HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET /api/recipes?search=text&category=1&
func (h *RecipeHandler) SearchRecipes(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("search")
	catStr := r.URL.Query().Get("category")

	categoryID := 0
	if catStr != "" {
		if cid, err := strconv.Atoi(catStr); err == nil {
			categoryID = cid
		}
	}

	recipes, err := h.recipeService.SearchRecipes(r.Context(), query, categoryID)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, recipes)
}
