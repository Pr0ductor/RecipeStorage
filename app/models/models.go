package models

import "time"

type Recipe struct {
	ID          int          `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Ingredients []Ingredient `json:"ingredients" `
	Steps       []Step       `json:"steps"`
	PrepTime    int          `json:"prep_time"`
	CookTime    int          `json:"cook_time"`
	Difficulty  Difficulty   `json:"difficulty"`
	Category    []Category   `json:"category"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Ingredient struct {
	ID       int    `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	RecipeID int    `json:"recipe_id" db:"recipe_id"`
	Amount   string `json:"amount" db:"amount"`
	Unit     string `json:"unit" db:"unit"` //единица изм
}

type Category struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	//завтрак суп быстрый и тд
}

type RecipeCategory struct {
	RecipeID   int `db:"recipe_id"`
	CategoryID int `db:"category_id"`
}
type Step struct {
	ID          int    `json:"id" db:"id"`
	RecipeID    int    `json:"recipe_id" db:"recipe_id"`
	Description string `json:"description" db:"description"`
	Order       int    `json:"order" db:"order_index"`     //номер шага
	Timer       *int   `json:"timer,omitempty" db:"timer"` // таймер в минутах
}

type CreateCategoryRequest struct {
	Name string `json:"name"`
}

type UpdateCategoryRequest struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreateRecipeRequest struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Ingredients []Ingredient `json:"ingredients"`
	Steps       []Step       `json:"steps"`
	PrepTime    int          `json:"prep_time"` // в минутах
	CookTime    int          `json:"cook_time"`
	Difficulty  Difficulty   `json:"difficulty"`
	Category    []Category   `json:"category"`
}

type UpdateRecipeRequest struct {
	ID          int          `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Ingredients []Ingredient `json:"ingredients"`
	Steps       []Step       `json:"steps"`
	PrepTime    int          `json:"prep_time"`
	CookTime    int          `json:"cook_time"`
	Difficulty  Difficulty   `json:"difficulty"`
	Category    []Category   `json:"category"`
}
