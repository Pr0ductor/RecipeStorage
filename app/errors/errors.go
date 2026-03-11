package errors

import "fmt"

type AppError interface {
	error
	StatusCode() int
	PublicMessage() string
}

type RecipeNotFoundError struct {
	ID int
}

func (e *RecipeNotFoundError) Error() string {
	return fmt.Sprintf("recipe with id %d not found", e.ID)
}

func (e *RecipeNotFoundError) StatusCode() int {
	return 404
}

func (e *RecipeNotFoundError) PublicMessage() string {
	return e.Error()
}

type RecipeValidationError struct {
	Field   string
	Message string
}

func (e *RecipeValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

func (e *RecipeValidationError) StatusCode() int {
	return 400
}

func (e *RecipeValidationError) PublicMessage() string {
	return e.Message
}

type RecipeUpdateError struct {
	Operation string
	Err       error
}

func (e *RecipeUpdateError) Error() string {
	return fmt.Sprintf("failed to %s recipe: %v", e.Operation, e.Err)
}

func (e *RecipeUpdateError) StatusCode() int {
	return 500
}

func (e *RecipeUpdateError) PublicMessage() string {
	return "Failed to update recipe"
}

type CategoryNotFoundError struct {
	ID int
}

func (e *CategoryNotFoundError) Error() string {
	return fmt.Sprintf("category with id %d not found", e.ID)
}

func (e *CategoryNotFoundError) StatusCode() int {
	return 404
}

func (e *CategoryNotFoundError) PublicMessage() string {
	return e.Error()
}

type CategoryConflictError struct {
	Name    string
	Message string
}

func (e *CategoryConflictError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("category with name '%s' already exists", e.Name)
}

func (e *CategoryConflictError) StatusCode() int {
	return 409
}

func (e *CategoryConflictError) PublicMessage() string {
	return e.Error()
}

type CategoryHasRecipesError struct {
	ID   int
	Name string
}

func (e *CategoryHasRecipesError) Error() string {
	return fmt.Sprintf("category '%s' (id: %d) has associated recipes", e.Name, e.ID)
}

func (e *CategoryHasRecipesError) StatusCode() int {
	return 409
}

func (e *CategoryHasRecipesError) PublicMessage() string {
	return fmt.Sprintf("Cannot delete category '%s': it has associated recipes", e.Name)
}

type InternalError struct {
	Operation string
	Err       error
}

func (e *InternalError) Error() string {
	return fmt.Sprintf("internal error in %s: %v", e.Operation, e.Err)
}

func (e *InternalError) StatusCode() int {
	return 500
}

func (e *InternalError) PublicMessage() string {
	return "Internal server error"
}
