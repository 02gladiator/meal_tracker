package dto

type SetGoalRequest struct {
	DailyCalories float64 `json:"daily_calories" binding:"required"`
	DailyProtein  float64 `json:"daily_protein" binding:"required"`
	DailyFat      float64 `json:"daily_fat" binding:"required"`
	DailyCarbs    float64 `json:"daily_carbs" binding:"required"`
}
