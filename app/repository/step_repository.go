package repository

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/models"
)

type StepRepository struct {
	db *sql.DB
}

func NewStepRepository(db *sql.DB) *StepRepository {
	return &StepRepository{db: db}
}

func (r *StepRepository) Create(ctx context.Context, step *models.Step) error {
	query := `INSERT INTO steps (recipe_id, description, order_index, timer) 
	          VALUES ($1, $2, $3, $4) RETURNING id`

	return r.db.QueryRowContext(ctx, query,
		step.RecipeID, step.Description, step.Order, step.Timer,
	).Scan(&step.ID)
}

func (r *StepRepository) GetByRecipeID(ctx context.Context, recipeID int) ([]models.Step, error) {
	query := `SELECT id, recipe_id, description, order_index, timer 
	          FROM steps WHERE recipe_id = $1 ORDER BY order_index`

	rows, err := r.db.QueryContext(ctx, query, recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []models.Step
	for rows.Next() {
		var step models.Step
		err := rows.Scan(
			&step.ID,
			&step.RecipeID,
			&step.Description,
			&step.Order,
			&step.Timer,
		)
		if err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}
	return steps, nil
}

func (r *StepRepository) DeleteByRecipeID(ctx context.Context, recipeID int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM steps WHERE recipe_id = $1", recipeID)
	return err
}

func (r *StepRepository) Update(ctx context.Context, step *models.Step) error {
	query := `UPDATE steps SET description=$1, order_index=$2, timer=$3 
	          WHERE id=$4`

	_, err := r.db.ExecContext(ctx, query,
		step.Description, step.Order, step.Timer, step.ID,
	)
	return err
}

func (r *StepRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM steps WHERE id = $1", id)
	return err
}
