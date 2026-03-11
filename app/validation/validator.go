package validation

import (
	"egorov-recipe-storage/app/models"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrZeroValue         = errors.New("значение должно быть больше 0")
	ErrTitleRequired     = errors.New("название рецепта обязательно")
	ErrTitleTooLong      = errors.New("название рецепта слишком длинное (макс. 200 символов)")
	ErrInvalidDifficulty = errors.New("сложность должна быть: easy, medium или hard")
	ErrEmptyIngredients  = errors.New("рецепт должен содержать хотя бы один ингредиент")
	ErrEmptySteps        = errors.New("рецепт должен содержать хотя бы один шаг")
	ErrEmptyCategories   = errors.New("рецепт должен принадлежать хотя бы к одной категории")

	ErrIngredientNameRequired = errors.New("название ингредиента обязательно")
	ErrIngredientNameTooLong  = errors.New("название ингредиента слишком длинное (макс. 200 символов)")
	ErrUnitTooLong            = errors.New("единица измерения слишком длинная (макс. 50 символов)")

	ErrStepDescriptionRequired = errors.New("описание шага обязательно")
	ErrStepDescriptionTooLong  = errors.New("описание шага слишком длинное (макс. 1000 символов)")
	ErrStepOrderInvalid        = errors.New("порядковый номер шага должен быть положительным числом")
	ErrTimerInvalid            = errors.New("таймер должен быть положительным числом")

	ErrCategoryNameRequired = errors.New("название категории обязательно")
	ErrCategoryNameTooLong  = errors.New("название категории слишком длинное (макс. 100 символов)")
)

func ValidateRecipeRequest(req interface{}) error {
	switch v := req.(type) {
	case *models.CreateRecipeRequest:
		return validateRecipeRequestCommon(v.Title, v.Description, v.Ingredients, v.Steps, v.PrepTime, v.CookTime, v.Difficulty, v.Category)
	case *models.UpdateRecipeRequest:
		if v.ID <= 0 {
			return errors.New("ID рецепта должен быть положительным числом")
		}
		return validateRecipeRequestCommon(v.Title, v.Description, v.Ingredients, v.Steps, v.PrepTime, v.CookTime, v.Difficulty, v.Category)
	default:
		return errors.New("неверный тип запроса")
	}
}

func validateRecipeRequestCommon(title, description string, ingredients []models.Ingredient, steps []models.Step, prepTime, cookTime int, difficulty models.Difficulty, categories []models.Category) error {
	if strings.TrimSpace(title) == "" {
		return ErrTitleRequired
	}
	if utf8.RuneCountInString(title) > 200 {
		return ErrTitleTooLong
	}

	if prepTime <= 0 {
		return ErrZeroValue
	}
	if cookTime <= 0 {
		return ErrZeroValue
	}

	if !IsValidDifficulty(difficulty) {
		return ErrInvalidDifficulty
	}

	if len(ingredients) == 0 {
		return ErrEmptyIngredients
	}
	for i, ing := range ingredients {
		if err := ValidateIngredient(&ing, i+1); err != nil {
			return err
		}
	}

	if len(steps) == 0 {
		return ErrEmptySteps
	}

	stepOrders := make(map[int]bool)
	for i, step := range steps {
		if err := ValidateStep(&step, i+1); err != nil {
			return err
		}
		if stepOrders[step.Order] {
			return errors.New("номера шагов не должны повторяться")
		}
		stepOrders[step.Order] = true
	}

	if len(categories) == 0 {
		return ErrEmptyCategories
	}
	for _, cat := range categories {
		if cat.ID <= 0 {
			return errors.New("ID категории должен быть положительным числом")
		}
	}

	return nil
}

func ValidateIngredient(ing *models.Ingredient, position int) error {
	if strings.TrimSpace(ing.Name) == "" {
		return errors.New("ингредиент #" + string(rune('0'+position)) + ": " + ErrIngredientNameRequired.Error())
	}
	if utf8.RuneCountInString(ing.Name) > 200 {
		return errors.New("ингредиент #" + string(rune('0'+position)) + ": " + ErrIngredientNameTooLong.Error())
	}

	if strings.TrimSpace(ing.Amount) == "" {
		return errors.New("ингредиент #" + string(rune('0'+position)) + ": количество обязательно")
	}

	if ing.Unit != "" && utf8.RuneCountInString(ing.Unit) > 50 {
		return errors.New("ингредиент #" + string(rune('0'+position)) + ": " + ErrUnitTooLong.Error())
	}

	return nil
}

func ValidateStep(step *models.Step, position int) error {
	if strings.TrimSpace(step.Description) == "" {
		return errors.New("шаг #" + string(rune('0'+position)) + ": " + ErrStepDescriptionRequired.Error())
	}
	if utf8.RuneCountInString(step.Description) > 1000 {
		return errors.New("шаг #" + string(rune('0'+position)) + ": " + ErrStepDescriptionTooLong.Error())
	}

	if step.Order <= 0 {
		return errors.New("шаг #" + string(rune('0'+position)) + ": " + ErrStepOrderInvalid.Error())
	}

	if step.Timer != nil && *step.Timer <= 0 {
		return errors.New("шаг #" + string(rune('0'+position)) + ": " + ErrTimerInvalid.Error())
	}

	return nil
}

func ValidateCreateCategoryRequest(req *models.CreateCategoryRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return ErrCategoryNameRequired
	}
	if utf8.RuneCountInString(req.Name) > 100 {
		return ErrCategoryNameTooLong
	}

	return nil
}

func ValidateUpdateCategoryRequest(req *models.UpdateCategoryRequest) error {
	if req.ID <= 0 {
		return errors.New("ID категории должен быть положительным числом")
	}

	if strings.TrimSpace(req.Name) == "" {
		return ErrCategoryNameRequired
	}
	if utf8.RuneCountInString(req.Name) > 100 {
		return ErrCategoryNameTooLong
	}

	return nil
}

func IsValidDifficulty(diff models.Difficulty) bool {
	switch diff {
	case models.DifficultyEasy, models.DifficultyMedium, models.DifficultyHard:
		return true
	default:
		return false
	}
}
