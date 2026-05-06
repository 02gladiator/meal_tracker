package event

type GoalUpdated struct {
	EventType     string  `json:"event_type"`
	UserID        int64   `json:"user_id"`
	DailyCalories float64 `json:"daily_calories"`
	DailyProtein  float64 `json:"daily_protein"`
	DailyFat      float64 `json:"daily_fat"`
	DailyCarbs    float64 `json:"daily_carbs"`
	UpdatedAt     string  `json:"updated_at"`
}
