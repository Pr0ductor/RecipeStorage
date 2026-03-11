package validation

import (
	"egorov-recipe-storage/app/models"
	"egorov-recipe-storage/app/validation"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateRecipeRequest(t *testing.T) {
	tests := []struct {
		name        string
		request     interface{}
		wantErr     bool
		errContains string
	}{
		{
			name: "Валидный CreateRecipeRequest",
			request: &models.CreateRecipeRequest{
				Title:      "Тестовый рецепт",
				PrepTime:   10,
				CookTime:   20,
				Difficulty: models.DifficultyEasy,
				Ingredients: []models.Ingredient{
					{Name: "Ингредиент 1", Amount: "100", Unit: "г"},
				},
				Steps: []models.Step{
					{Description: "Шаг 1", Order: 1},
				},
				Category: []models.Category{
					{ID: 1},
				},
			},
			wantErr: false,
		},
		{
			name: "Валидный UpdateRecipeRequest",
			request: &models.UpdateRecipeRequest{
				ID:         1,
				Title:      "Обновленный рецепт",
				PrepTime:   15,
				CookTime:   25,
				Difficulty: models.DifficultyMedium,
				Ingredients: []models.Ingredient{
					{Name: "Ингредиент", Amount: "200", Unit: "мл"},
				},
				Steps: []models.Step{
					{Description: "Шаг 1", Order: 1},
					{Description: "Шаг 2", Order: 2},
				},
				Category: []models.Category{
					{ID: 1},
					{ID: 2},
				},
			},
			wantErr: false,
		},

		{
			name: "Пустое название",
			request: &models.CreateRecipeRequest{
				Title:       "",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "название рецепта обязательно",
		},
		{
			name: "Слишком длинное название",
			request: &models.CreateRecipeRequest{
				Title:       "Очень длинное название рецепта, которое превышает допустимый лимит в двести символов и должно вызвать ошибку валидации потому что это слишком длинно для базы данных или отображения в интерфейсе пользователя",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "название рецепта слишком длинное",
		},
		{
			name: "Нулевое время приготовления",
			request: &models.CreateRecipeRequest{
				Title:       "Рецепт",
				PrepTime:    0,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "значение должно быть больше 0",
		},
		{
			name: "Неправильная сложность",
			request: &models.CreateRecipeRequest{
				Title:       "Рецепт",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  "super_hard",
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "сложность должна быть",
		},
		{
			name: "Нет ингредиентов",
			request: &models.CreateRecipeRequest{
				Title:       "Рецепт",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "рецепт должен содержать хотя бы один ингредиент",
		},
		{
			name: "Нет шагов",
			request: &models.CreateRecipeRequest{
				Title:       "Рецепт",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "рецепт должен содержать хотя бы один шаг",
		},
		{
			name: "Нет категорий",
			request: &models.CreateRecipeRequest{
				Title:       "Рецепт",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{},
			},
			wantErr:     true,
			errContains: "рецепт должен принадлежать хотя бы к одной категории",
		},
		{
			name: "Update с невалидным ID",
			request: &models.UpdateRecipeRequest{
				ID:          0,
				Title:       "Рецепт",
				PrepTime:    10,
				CookTime:    20,
				Difficulty:  models.DifficultyEasy,
				Ingredients: []models.Ingredient{{Name: "Ингредиент", Amount: "1"}},
				Steps:       []models.Step{{Description: "Шаг", Order: 1}},
				Category:    []models.Category{{ID: 1}},
			},
			wantErr:     true,
			errContains: "ID рецепта должен быть положительным числом",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateRecipeRequest(tt.request)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateIngredient(t *testing.T) {
	tests := []struct {
		name        string
		ingredient  models.Ingredient
		position    int
		wantErr     bool
		errContains string
	}{
		{
			name: "Валидный ингредиент",
			ingredient: models.Ingredient{
				Name:   "Мука",
				Amount: "200",
				Unit:   "г",
			},
			position: 1,
			wantErr:  false,
		},
		{
			name: "Ингредиент без единицы измерения",
			ingredient: models.Ingredient{
				Name:   "Соль",
				Amount: "щепотка",
				Unit:   "",
			},
			position: 2,
			wantErr:  false,
		},
		{
			name: "Пустое название",
			ingredient: models.Ingredient{
				Name:   "",
				Amount: "1",
				Unit:   "шт",
			},
			position:    3,
			wantErr:     true,
			errContains: "ингредиент #3: название ингредиента обязательно",
		},
		{
			name: "Пустое количество",
			ingredient: models.Ingredient{
				Name:   "Ингредиент",
				Amount: "",
				Unit:   "шт",
			},
			position:    4,
			wantErr:     true,
			errContains: "ингредиент #4: количество обязательно",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateIngredient(&tt.ingredient, tt.position)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateStep(t *testing.T) {
	tests := []struct {
		name        string
		step        models.Step
		position    int
		wantErr     bool
		errContains string
	}{
		{
			name: "Валидный шаг без таймера",
			step: models.Step{
				Description: "Нарезать овощи",
				Order:       1,
			},
			position: 1,
			wantErr:  false,
		},
		{
			name: "Валидный шаг с таймером",
			step: models.Step{
				Description: "Варить 10 минут",
				Order:       2,
				Timer:       intPtr(10),
			},
			position: 2,
			wantErr:  false,
		},
		{
			name: "Пустое описание",
			step: models.Step{
				Description: "",
				Order:       1,
			},
			position:    3,
			wantErr:     true,
			errContains: "шаг #3: описание шага обязательно",
		},
		{
			name: "Неверный порядковый номер",
			step: models.Step{
				Description: "Шаг",
				Order:       0,
			},
			position:    4,
			wantErr:     true,
			errContains: "шаг #4: порядковый номер шага должен быть положительным числом",
		},
		{
			name: "Отрицательный таймер",
			step: models.Step{
				Description: "Шаг с таймером",
				Order:       5,
				Timer:       intPtr(-5),
			},
			position:    5,
			wantErr:     true,
			errContains: "шаг #5: таймер должен быть положительным числом",
		},
		{
			name: "Нулевой таймер",
			step: models.Step{
				Description: "Шаг с нулевым таймером",
				Order:       6,
				Timer:       intPtr(0),
			},
			position:    6,
			wantErr:     true,
			errContains: "шаг #6: таймер должен быть положительным числом",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateStep(&tt.step, tt.position)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateCreateCategoryRequest(t *testing.T) {
	tests := []struct {
		name        string
		request     models.CreateCategoryRequest
		wantErr     bool
		errContains string
	}{
		{
			name: "Валидный запрос",
			request: models.CreateCategoryRequest{
				Name: "Десерты",
			},
			wantErr: false,
		},
		{
			name: "Пустое название",
			request: models.CreateCategoryRequest{
				Name: "",
			},
			wantErr:     true,
			errContains: "название категории обязательно",
		},
		{
			name: "Название с пробелами",
			request: models.CreateCategoryRequest{
				Name: "   ",
			},
			wantErr:     true,
			errContains: "название категории обязательно",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateCreateCategoryRequest(&tt.request)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateUpdateCategoryRequest(t *testing.T) {
	tests := []struct {
		name        string
		request     models.UpdateCategoryRequest
		wantErr     bool
		errContains string
	}{
		{
			name: "Валидный запрос",
			request: models.UpdateCategoryRequest{
				ID:   1,
				Name: "Обновленная категория",
			},
			wantErr: false,
		},
		{
			name: "Невалидный ID",
			request: models.UpdateCategoryRequest{
				ID:   0,
				Name: "Категория",
			},
			wantErr:     true,
			errContains: "ID категории должен быть положительным числом",
		},
		{
			name: "Отрицательный ID",
			request: models.UpdateCategoryRequest{
				ID:   -1,
				Name: "Категория",
			},
			wantErr:     true,
			errContains: "ID категории должен быть положительным числом",
		},
		{
			name: "Пустое название",
			request: models.UpdateCategoryRequest{
				ID:   1,
				Name: "",
			},
			wantErr:     true,
			errContains: "название категории обязательно",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateUpdateCategoryRequest(&tt.request)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidDifficulty(t *testing.T) {
	tests := []struct {
		name       string
		difficulty models.Difficulty
		wantValid  bool
	}{
		{"easy", models.DifficultyEasy, true},
		{"medium", models.DifficultyMedium, true},
		{"hard", models.DifficultyHard, true},
		{"пустая строка", models.Difficulty(""), false},
		{"неверное значение", models.Difficulty("очень сложно"), false},
		{"верхний регистр", models.Difficulty("EASY"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validation.IsValidDifficulty(tt.difficulty)
			assert.Equal(t, tt.wantValid, got)
		})
	}
}

func TestValidateRecipeRequestCommon_DuplicateStepOrders(t *testing.T) {
	request := &models.CreateRecipeRequest{
		Title:      "Рецепт",
		PrepTime:   10,
		CookTime:   20,
		Difficulty: models.DifficultyEasy,
		Ingredients: []models.Ingredient{
			{Name: "Ингредиент", Amount: "1"},
		},
		Steps: []models.Step{
			{Description: "Шаг 1", Order: 1},
			{Description: "Шаг 2", Order: 1},
		},
		Category: []models.Category{
			{ID: 1},
		},
	}

	err := validation.ValidateRecipeRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "номера шагов не должны повторяться")
}

func TestValidateRecipeRequestCommon_NegativeCategoryID(t *testing.T) {
	request := &models.CreateRecipeRequest{
		Title:      "Рецепт",
		PrepTime:   10,
		CookTime:   20,
		Difficulty: models.DifficultyEasy,
		Ingredients: []models.Ingredient{
			{Name: "Ингредиент", Amount: "1"},
		},
		Steps: []models.Step{
			{Description: "Шаг", Order: 1},
		},
		Category: []models.Category{
			{ID: -1},
		},
	}

	err := validation.ValidateRecipeRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID категории должен быть положительным числом")
}

func TestValidateRecipeRequestCommon_ZeroCategoryID(t *testing.T) {
	request := &models.CreateRecipeRequest{
		Title:      "Рецепт",
		PrepTime:   10,
		CookTime:   20,
		Difficulty: models.DifficultyEasy,
		Ingredients: []models.Ingredient{
			{Name: "Ингредиент", Amount: "1"},
		},
		Steps: []models.Step{
			{Description: "Шаг", Order: 1},
		},
		Category: []models.Category{
			{ID: 0},
		},
	}

	err := validation.ValidateRecipeRequest(request)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID категории должен быть положительным числом")
}

func intPtr(i int) *int {
	return &i
}
