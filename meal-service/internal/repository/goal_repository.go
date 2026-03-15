package repository

import (
	"meal-tracker/meal-service/internal/model"

	"github.com/jmoiron/sqlx"
)

type GoalRepository struct {
	db *sqlx.DB
}

func NewGoalRepository(db *sqlx.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

func (r *GoalRepository) Upsert(goal *model.NutritionGoal) error {

	query := `
	INSERT INTO nutrition_goals
	(user_id, daily_calories, daily_protein, daily_fat, daily_carbs)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (user_id)
	DO UPDATE SET
		daily_calories = EXCLUDED.daily_calories,
		daily_protein = EXCLUDED.daily_protein,
		daily_fat = EXCLUDED.daily_fat,
		daily_carbs = EXCLUDED.daily_carbs,
		updated_at = NOW()
	RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(
		query,
		goal.UserID,
		goal.DailyCalories,
		goal.DailyProtein,
		goal.DailyFat,
		goal.DailyCarbs,
	).Scan(&goal.ID, &goal.CreatedAt, &goal.UpdatedAt)
}

func (r *GoalRepository) GetByUserID(userID int64) (*model.NutritionGoal, error) {

	query := `
	SELECT *
	FROM nutrition_goals
	WHERE user_id = $1
	`

	var goal model.NutritionGoal

	err := r.db.Get(&goal, query, userID)
	if err != nil {
		return nil, err
	}

	return &goal, nil
}
