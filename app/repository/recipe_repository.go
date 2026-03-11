package repository

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/models"
	"fmt"
)

type RecipeRepository struct {
	db *sql.DB
}

func NewRecipeRepository(db *sql.DB) *RecipeRepository {
	return &RecipeRepository{db: db}
}

func (r *RecipeRepository) Create(ctx context.Context, recipe *models.Recipe) error {
	query := `INSERT INTO recipes (title, description, prep_time, cook_time, difficulty) 
	          VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`

	return r.db.QueryRowContext(ctx, query,
		recipe.Title, recipe.Description, recipe.PrepTime, recipe.CookTime, recipe.Difficulty,
	).Scan(&recipe.ID, &recipe.CreatedAt, &recipe.UpdatedAt)
}

func (r *RecipeRepository) GetByID(ctx context.Context, id int) (*models.Recipe, error) {
	query := `SELECT id, title, description, prep_time, cook_time, difficulty, created_at, updated_at 
	          FROM recipes WHERE id = $1`

	recipe := &models.Recipe{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&recipe.ID, &recipe.Title, &recipe.Description, &recipe.PrepTime,
		&recipe.CookTime, &recipe.Difficulty, &recipe.CreatedAt, &recipe.UpdatedAt,
	)
	return recipe, err
}

func (r *RecipeRepository) Update(ctx context.Context, recipe *models.Recipe) error {
	query := `UPDATE recipes SET title=$1, description=$2, prep_time=$3, cook_time=$4, 
	          difficulty=$5, updated_at=CURRENT_TIMESTAMP WHERE id=$6`

	_, err := r.db.ExecContext(ctx, query,
		recipe.Title, recipe.Description, recipe.PrepTime, recipe.CookTime,
		recipe.Difficulty, recipe.ID,
	)
	return err
}

func (r *RecipeRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM recipes WHERE id=$1", id)
	return err
}

func (r *RecipeRepository) List(ctx context.Context, limit, offset int) ([]models.Recipe, error) {
	query := `SELECT id, title, description, prep_time, cook_time, difficulty, created_at, updated_at 
	          FROM recipes ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []models.Recipe
	for rows.Next() {
		var recipe models.Recipe
		err := rows.Scan(
			&recipe.ID, &recipe.Title, &recipe.Description, &recipe.PrepTime,
			&recipe.CookTime, &recipe.Difficulty, &recipe.CreatedAt, &recipe.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, recipe)
	}
	return recipes, nil
}

func (r *RecipeRepository) Search(ctx context.Context, text string, categoryID int) ([]models.Recipe, error) {
	query := `
        SELECT DISTINCT r.id, r.title, r.description, r.prep_time, r.cook_time,
                        r.difficulty, r.created_at, r.updated_at
        FROM recipes r
        LEFT JOIN recipe_categories rc ON r.id = rc.recipe_id
        WHERE 1=1
    `

	args := []any{}
	argIndex := 1

	if text != "" {
		query += fmt.Sprintf(" AND r.title ILIKE $%d", argIndex)
		args = append(args, "%"+text+"%")
		argIndex++
	}

	if categoryID > 0 {
		query += fmt.Sprintf(" AND rc.category_id = $%d", argIndex)
		args = append(args, categoryID)
		argIndex++
	}

	query += " ORDER BY r.created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []models.Recipe
	for rows.Next() {
		var recipe models.Recipe
		err := rows.Scan(
			&recipe.ID, &recipe.Title, &recipe.Description, &recipe.PrepTime,
			&recipe.CookTime, &recipe.Difficulty, &recipe.CreatedAt, &recipe.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		recipes = append(recipes, recipe)
	}

	return recipes, nil
}
