package repository

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/models"
)

type IngredientRepository struct {
	db *sql.DB
}

func NewIngredientRepository(db *sql.DB) *IngredientRepository {
	return &IngredientRepository{db: db}
}

func (r *IngredientRepository) Create(ctx context.Context, ingredient *models.Ingredient) error {
	query := `INSERT INTO ingredients (name, recipe_id, amount, unit) 
	          VALUES ($1, $2, $3, $4) RETURNING id`

	return r.db.QueryRowContext(ctx, query,
		ingredient.Name, ingredient.RecipeID, ingredient.Amount, ingredient.Unit,
	).Scan(&ingredient.ID)
}

func (r *IngredientRepository) GetByRecipeID(ctx context.Context, recipeID int) ([]models.Ingredient, error) {
	query := `SELECT id, name, recipe_id, amount, unit 
	          FROM ingredients WHERE recipe_id = $1`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []models.Ingredient
	for rows.Next() {
		var ingredient models.Ingredient
		err := rows.Scan(
			&ingredient.ID,
			&ingredient.Name,
			&ingredient.RecipeID,
			&ingredient.Amount,
			&ingredient.Unit,
		)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}
	return ingredients, nil
}

func (r *IngredientRepository) DeleteByRecipeID(ctx context.Context, recipeID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM ingredients WHERE recipe_id = $1", recipeID)
	return err
}
