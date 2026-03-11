package repository

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/models"
)

type RecipeCategoryRepository struct {
	db *sql.DB
}

func NewRecipeCategoryRepository(db *sql.DB) *RecipeCategoryRepository {
	return &RecipeCategoryRepository{db: db}
}

func (r *RecipeCategoryRepository) AddCategoryToRecipe(ctx context.Context, recipeID, categoryID int) error {
	query := `INSERT INTO recipe_categories (recipe_id, category_id) VALUES ($1, $2)`
	_, err := r.db.ExecContext(ctx, query, recipeID, categoryID)
	return err
}

func (r *RecipeCategoryRepository) RemoveCategoryFromRecipe(ctx context.Context, recipeID, categoryID int) error {
	query := `DELETE FROM recipe_categories WHERE recipe_id = $1 AND category_id = $2`
	_, err := r.db.ExecContext(ctx, query, recipeID, categoryID)
	return err
}

func (r *RecipeCategoryRepository) RemoveAllCategoriesFromRecipe(ctx context.Context, recipeID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM recipe_categories WHERE recipe_id = $1", recipeID)
	return err
}

func (r *RecipeCategoryRepository) GetCategoriesByRecipeID(ctx context.Context, recipeID int) ([]models.Category, error) {
	query := `SELECT c.id, c.name
	          FROM categories c
	          JOIN recipe_categories rc ON c.id = rc.category_id
	          WHERE rc.recipe_id = $1`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(
			&category.ID,
			&category.Name,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
