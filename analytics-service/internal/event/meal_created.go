package event

type MealCreated struct {
	EventType string `json:"event_type"`
	MealID    int64  `json:"meal_id"`
	UserID    int64  `json:"user_id"`
	Date      string `json:"date"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
}
