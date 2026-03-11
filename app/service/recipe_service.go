package service

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/errors"
	"egorov-recipe-storage/app/models"
	"egorov-recipe-storage/app/repository"
	"time"
)

type RecipeService struct {
	recipeRepo     *repository.RecipeRepository
	ingredientRepo *repository.IngredientRepository
	stepRepo       *repository.StepRepository
	categoryRepo   *repository.CategoryRepository
	recipeCatRepo  *repository.RecipeCategoryRepository
}

func NewRecipeService(
	recipeRepo *repository.RecipeRepository,
	ingredientRepo *repository.IngredientRepository,
	stepRepo *repository.StepRepository,
	categoryRepo *repository.CategoryRepository,
	recipeCatRepo *repository.RecipeCategoryRepository,
) *RecipeService {
	return &RecipeService{
		recipeRepo:     recipeRepo,
		ingredientRepo: ingredientRepo,
		stepRepo:       stepRepo,
		categoryRepo:   categoryRepo,
		recipeCatRepo:  recipeCatRepo,
	}
}

func (s *RecipeService) GetRecipeByID(ctx context.Context, id int) (*models.Recipe, error) {
	recipe, err := s.recipeRepo.GetByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, &errors.RecipeNotFoundError{ID: id}
		}
		return nil, &errors.InternalError{Operation: "get recipe", Err: err}
	}

	ingredients, err := s.ingredientRepo.GetByRecipeID(ctx, id)
	if err != nil {
		return nil, &errors.InternalError{Operation: "get ingredients", Err: err}
	}
	recipe.Ingredients = ingredients

	steps, err := s.stepRepo.GetByRecipeID(ctx, id)
	if err != nil {
		return nil, &errors.InternalError{Operation: "get steps", Err: err}
	}
	recipe.Steps = steps

	categories, err := s.recipeCatRepo.GetCategoriesByRecipeID(ctx, id)
	if err != nil {
		return nil, &errors.InternalError{Operation: "get categories", Err: err}
	}
	recipe.Category = categories

	return recipe, nil
}

func (s *RecipeService) CreateRecipe(ctx context.Context, req *models.CreateRecipeRequest) (int, error) {
	for _, cat := range req.Category {
		exists, err := s.categoryRepo.ExistsById(ctx, cat.ID)
		if err != nil {
			return 0, &errors.InternalError{Operation: "check category existence", Err: err}
		}
		if !exists {
			return 0, &errors.CategoryNotFoundError{ID: cat.ID}
		}
	}

	recipe := &models.Recipe{
		Title:       req.Title,
		Description: req.Description,
		Ingredients: req.Ingredients,
		Steps:       req.Steps,
		PrepTime:    req.PrepTime,
		CookTime:    req.CookTime,
		Difficulty:  req.Difficulty,
		Category:    req.Category,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.recipeRepo.Create(ctx, recipe); err != nil {
		return 0, &errors.InternalError{Operation: "create recipe", Err: err}
	}
	recipeID := recipe.ID

	for i := range recipe.Ingredients {
		recipe.Ingredients[i].RecipeID = recipeID
		if err := s.ingredientRepo.Create(ctx, &recipe.Ingredients[i]); err != nil {
			return 0, &errors.InternalError{Operation: "create ingredient", Err: err}
		}
	}

	for i := range recipe.Steps {
		recipe.Steps[i].RecipeID = recipeID
		if err := s.stepRepo.Create(ctx, &recipe.Steps[i]); err != nil {
			return 0, &errors.InternalError{Operation: "create step", Err: err}
		}
	}

	for _, cat := range recipe.Category {
		if err := s.recipeCatRepo.AddCategoryToRecipe(ctx, recipeID, cat.ID); err != nil {
			return 0, &errors.InternalError{Operation: "add category to recipe", Err: err}
		}
	}

	return recipeID, nil
}

func (s *RecipeService) UpdateRecipe(ctx context.Context, req *models.UpdateRecipeRequest) error {

	_, err := s.recipeRepo.GetByID(ctx, req.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return &errors.RecipeNotFoundError{ID: req.ID}
		}
		return &errors.InternalError{Operation: "Get recipe", Err: err}
	}

	for _, cat := range req.Category {
		exists, err := s.categoryRepo.ExistsById(ctx, cat.ID)
		if err != nil {
			return &errors.InternalError{Operation: "ExistsByID", Err: err}
		}
		if !exists {
			return &errors.CategoryNotFoundError{ID: cat.ID}
		}
	}

	recipe := &models.Recipe{
		ID:          req.ID,
		Title:       req.Title,
		Description: req.Description,
		Ingredients: req.Ingredients,
		Steps:       req.Steps,
		PrepTime:    req.PrepTime,
		CookTime:    req.CookTime,
		Difficulty:  req.Difficulty,
		Category:    req.Category,
		UpdatedAt:   time.Now(),
	}

	if err := s.recipeRepo.Update(ctx, recipe); err != nil {
		return &errors.RecipeUpdateError{Operation: "Update", Err: err}
	}

	if err := s.ingredientRepo.DeleteByRecipeID(ctx, recipe.ID); err != nil {
		return &errors.RecipeUpdateError{Operation: "Delete ingredients", Err: err}
	}

	for i := range recipe.Ingredients {
		recipe.Ingredients[i].RecipeID = recipe.ID
		if err := s.ingredientRepo.Create(ctx, &recipe.Ingredients[i]); err != nil {
			return &errors.RecipeUpdateError{Operation: "Create ingredients", Err: err}
		}
	}

	if err := s.stepRepo.DeleteByRecipeID(ctx, recipe.ID); err != nil {
		return &errors.RecipeUpdateError{Operation: "Delete steps", Err: err}
	}
	for i := range recipe.Steps {
		recipe.Steps[i].RecipeID = recipe.ID
		if err := s.stepRepo.Create(ctx, &recipe.Steps[i]); err != nil {
			return &errors.RecipeUpdateError{Operation: "Create steps", Err: err}
		}
	}

	if err := s.recipeCatRepo.RemoveAllCategoriesFromRecipe(ctx, recipe.ID); err != nil {
		return &errors.RecipeUpdateError{Operation: "Remove categories", Err: err}
	}
	for _, cat := range recipe.Category {
		if err := s.recipeCatRepo.AddCategoryToRecipe(ctx, recipe.ID, cat.ID); err != nil {
			return &errors.RecipeUpdateError{Operation: "Add categories", Err: err}
		}
	}

	return nil
}

func (s *RecipeService) DeleteRecipe(ctx context.Context, id int) error {

	_, err := s.recipeRepo.GetByID(ctx, id)
	if err != nil {
		return &errors.RecipeNotFoundError{ID: id}
	}

	if err := s.ingredientRepo.DeleteByRecipeID(ctx, id); err != nil {
		return &errors.InternalError{Operation: "delete ingredients", Err: err}
	}

	if err := s.stepRepo.DeleteByRecipeID(ctx, id); err != nil {
		return &errors.InternalError{Operation: "delete steps", Err: err}
	}

	if err := s.recipeCatRepo.RemoveAllCategoriesFromRecipe(ctx, id); err != nil {
		return &errors.InternalError{Operation: "remove categories", Err: err}
	}

	if err := s.recipeRepo.Delete(ctx, id); err != nil {
		return &errors.InternalError{Operation: "delete recipe", Err: err}
	}
	return nil
}

func (s *RecipeService) AddCategory(ctx context.Context, recipeID, catID int) error {
	_, err := s.recipeRepo.GetByID(ctx, recipeID)
	if err != nil {
		if err == sql.ErrNoRows {
			return &errors.RecipeNotFoundError{ID: recipeID}
		}
		return &errors.InternalError{Operation: "get recipe", Err: err}
	}

	exists, err := s.categoryRepo.ExistsById(ctx, catID)
	if err != nil {
		return &errors.InternalError{Operation: "ExistsByID", Err: err}
	}
	if !exists {
		return &errors.CategoryNotFoundError{ID: catID}
	}

	if err := s.recipeCatRepo.AddCategoryToRecipe(ctx, recipeID, catID); err != nil {
		return &errors.InternalError{Operation: "add category to recipe", Err: err}
	}

	return nil
}

func (s *RecipeService) RemoveCategory(ctx context.Context, recipeID, catID int) error {
	_, err := s.recipeRepo.GetByID(ctx, recipeID)
	if err != nil {
		if err == sql.ErrNoRows {
			return &errors.RecipeNotFoundError{ID: recipeID}
		}
		return &errors.InternalError{Operation: "get recipe", Err: err}
	}

	exists, err := s.categoryRepo.ExistsById(ctx, catID)
	if err != nil {
		return &errors.InternalError{Operation: "ExistsByID", Err: err}
	}
	if !exists {
		return &errors.CategoryNotFoundError{ID: catID}
	}
	if err := s.recipeCatRepo.RemoveCategoryFromRecipe(ctx, recipeID, catID); err != nil {
		return &errors.InternalError{Operation: "remove category from recipe", Err: err}
	}

	return nil
}

func (s *RecipeService) SearchRecipes(ctx context.Context, text string, categoryID int) ([]*models.Recipe, error) {
	if categoryID > 0 {
		exists, err := s.categoryRepo.ExistsById(ctx, categoryID)
		if err != nil {
			return nil, &errors.InternalError{Operation: "check category existence", Err: err}
		}
		if !exists {
			return nil, &errors.CategoryNotFoundError{ID: categoryID}
		}
	}

	rawRecipes, err := s.recipeRepo.Search(ctx, text, categoryID)
	if err != nil {
		return nil, &errors.InternalError{Operation: "search recipes", Err: err}
	}

	recipes := make([]*models.Recipe, 0, len(rawRecipes))
	for i := range rawRecipes {
		recipes = append(recipes, &rawRecipes[i])
	}

	for _, r := range recipes {
		if err := s.fillRecipe(ctx, r); err != nil {
			return nil, err
		}
	}

	return recipes, nil
}

func (s *RecipeService) fillRecipe(ctx context.Context, r *models.Recipe) error {
	ing, err := s.ingredientRepo.GetByRecipeID(ctx, r.ID)
	if err != nil {
		return &errors.InternalError{Operation: "get ingredients for recipe", Err: err}
	}
	r.Ingredients = ing

	steps, err := s.stepRepo.GetByRecipeID(ctx, r.ID)
	if err != nil {
		return &errors.InternalError{Operation: "get steps for recipe", Err: err}
	}
	r.Steps = steps

	cats, err := s.recipeCatRepo.GetCategoriesByRecipeID(ctx, r.ID)
	if err != nil {
		return &errors.InternalError{Operation: "get categories for recipe", Err: err}
	}
	r.Category = cats

	return nil
}
