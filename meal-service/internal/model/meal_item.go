package model

import "time"

type MealItem struct {
	ID          int64     `db:"id" json:"id"`
	MealID      int64     `db:"meal_id" json:"meal_id"`
	ProductID   string    `db:"product_id" json:"product_id"`
	ProductName string    `db:"product_name" json:"product_name"`
	Grams       float64   `db:"grams" json:"grams"`
	Calories    float64   `db:"calories" json:"calories"`
	Protein     float64   `db:"protein" json:"protein"`
	Fat         float64   `db:"fat" json:"fat"`
	Carbs       float64   `db:"carbs" json:"carbs"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
