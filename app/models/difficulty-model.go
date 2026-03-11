package models

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

func (d Difficulty) GetDescription() string {
	descriptions := map[Difficulty]string{
		DifficultyEasy:   "Простой",
		DifficultyMedium: "Средний",
		DifficultyHard:   "Сложный",
	}
	return descriptions[d]
}

func (d Difficulty) String() string {
	return string(d)
}
