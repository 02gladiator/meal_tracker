package event

type MealItemAdded struct {
	EventType   string  `json:"event_type"`
	MealID      int64   `json:"meal_id"`
	ItemID      int64   `json:"item_id"`
	UserID      int64   `json:"user_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Grams       float64 `json:"grams"`
	Calories    float64 `json:"calories"`
	Protein     float64 `json:"protein"`
	Fat         float64 `json:"fat"`
	Carbs       float64 `json:"carbs"`
	CreatedAt   string  `json:"created_at"`
}
