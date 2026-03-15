package dto

type CreateProductRequest struct {
	Name         string  `json:"name" binding:"required"`
	Category     string  `json:"category" binding:"required"`
	Calories100g float64 `json:"calories_100g" binding:"required"`
	Protein100g  float64 `json:"protein_100g" binding:"required"`
	Fat100g      float64 `json:"fat_100g" binding:"required"`
	Carbs100g    float64 `json:"carbs_100g" binding:"required"`
}
