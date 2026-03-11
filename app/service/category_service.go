package service

import (
	"context"
	"database/sql"
	"egorov-recipe-storage/app/errors"
	"fmt"
	"strings"

	"egorov-recipe-storage/app/models"
	"egorov-recipe-storage/app/repository"
)

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo}
}

func (s *CategoryService) CreateCategory(ctx context.Context, req models.CreateCategoryRequest) (*models.Category, error) {

	exists, err := s.repo.NameExists(ctx, req.Name)
	if err != nil {
		return nil, &errors.InternalError{Operation: "check category name unique", Err: err}
	}
	if exists {
		return nil, &errors.CategoryConflictError{Name: req.Name}
	}

	category := &models.Category{
		Name: strings.TrimSpace(req.Name),
	}
	category, err = s.repo.Create(ctx, category)
	if err != nil {
		return nil, &errors.InternalError{Operation: "create category", Err: err}
	}

	return category, nil
}

func (s *CategoryService) UpdateCategory(ctx context.Context, req models.UpdateCategoryRequest) (*models.Category, error) {

	existing, err := s.repo.GetByID(ctx, req.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, &errors.CategoryNotFoundError{ID: req.ID}
		}
		return nil, &errors.InternalError{Operation: "get category for update", Err: err}
	}

	if existing.Name != req.Name {
		exists, err := s.repo.NameExists(ctx, req.Name, req.ID)
		if err != nil {
			return nil, &errors.InternalError{Operation: "check category name uniqueness", Err: err}
		}
		if exists {
			return nil, &errors.CategoryConflictError{
				Name: req.Name,
			}
		}
	}

	category := &models.Category{
		ID:   req.ID,
		Name: strings.TrimSpace(req.Name),
	}

	err = s.repo.Update(ctx, category)
	if err != nil {
		return nil, &errors.InternalError{Operation: "update category", Err: err}
	}

	updatedCategory, err := s.repo.GetByID(ctx, category.ID)
	if err != nil {
		return nil, &errors.InternalError{Operation: "get updated category", Err: err}
	}

	return updatedCategory, nil
}

func (s *CategoryService) DeleteCategory(ctx context.Context, id int) error {
	exists, err := s.repo.ExistsById(ctx, id)
	if err != nil {
		return &errors.InternalError{Operation: "check category existence", Err: err}
	}
	if !exists {
		return &errors.CategoryNotFoundError{ID: id}
	}

	hasRecipes, err := s.repo.HasRecipes(ctx, id)
	if err != nil {
		return &errors.InternalError{Operation: "check category usage", Err: err}
	}
	if hasRecipes {
		category, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return &errors.InternalError{Operation: "get category for conflict error", Err: err}
		}
		return &errors.CategoryConflictError{
			Message: fmt.Sprintf("Cannot delete category '%s': it has associated recipes", category.Name),
		}
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		return &errors.InternalError{Operation: "delete category", Err: err}
	}

	return nil
}

func (s *CategoryService) GetCategoryByID(ctx context.Context, id int) (*models.Category, error) {
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, &errors.CategoryNotFoundError{ID: id}
		}
		return nil, &errors.InternalError{Operation: "GetCategoryByID"}
	}
	return category, nil
}

func (s *CategoryService) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	categories, err := s.repo.GetAllCategories(ctx)
	if err != nil {
		return nil, &errors.InternalError{Operation: "GetCategories"}
	}
	return categories, nil
}
