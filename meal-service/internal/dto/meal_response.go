package dto

type MealItemResponse struct {
	ID          int64   `json:"id"`
	ProductName string  `json:"product_name"`
	Grams       float64 `json:"grams"`
	Calories    float64 `json:"calories"`
	Protein     float64 `json:"protein"`
	Fat         float64 `json:"fat"`
	Carbs       float64 `json:"carbs"`
}

type MealResponse struct {
	ID       int64              `json:"id"`
	Type     string             `json:"type"`
	MealDate string             `json:"meal_date"`
	Items    []MealItemResponse `json:"items"`
}
