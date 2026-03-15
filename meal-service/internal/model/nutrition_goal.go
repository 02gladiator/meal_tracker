package model

import "time"

type NutritionGoal struct {
	ID            int64     `db:"id" json:"id"`
	UserID        int64     `db:"user_id" json:"user_id"`
	DailyCalories float64   `db:"daily_calories" json:"daily_calories"`
	DailyProtein  float64   `db:"daily_protein" json:"daily_protein"`
	DailyFat      float64   `db:"daily_fat" json:"daily_fat"`
	DailyCarbs    float64   `db:"daily_carbs" json:"daily_carbs"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}
