package repository

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/models"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category *models.Category) (*models.Category, error) {
	query := `INSERT INTO categories (name) VALUES ($1) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, category.Name).Scan(&category.ID)
	return category, err
}

func (r *CategoryRepository) GetByID(ctx context.Context, id int) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = $1`
	category := &models.Category{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&category.ID, &category.Name)
	return category, err
}

func (r *CategoryRepository) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func (r *CategoryRepository) Update(ctx context.Context, category *models.Category) error {
	query := `UPDATE categories SET name=$1 WHERE id=$2`
	_, err := r.db.ExecContext(ctx, query, category.Name, category.ID)
	return err
}

func (r *CategoryRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM categories WHERE id=$1", id)
	return err
}

func (r *CategoryRepository) HasRecipes(ctx context.Context, categoryID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM recipe_categories WHERE category_id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, categoryID).Scan(&exists)
	return exists, err
}

func (r *CategoryRepository) NameExists(ctx context.Context, name string, excludeID ...int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM categories WHERE LOWER(name) = LOWER($1)`

	if len(excludeID) > 0 {
		query += ` AND id != $2)`
		var exists bool
		err := r.db.QueryRowContext(ctx, query, name, excludeID[0]).Scan(&exists)
		return exists, err
	}

	query += ")"
	var exists bool
	err := r.db.QueryRowContext(ctx, query, name).Scan(&exists)
	return exists, err
}

func (r *CategoryRepository) ExistsById(ctx context.Context, id int) (bool, error) {
	query := `SELECT EXISTS(SELECT id FROM categories WHERE id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	return exists, err
}
