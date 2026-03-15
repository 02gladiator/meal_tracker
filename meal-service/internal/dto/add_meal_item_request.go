package dto

type AddMealItemRequest struct {
	ProductID string  `json:"product_id" binding:"required"`
	Grams     float64 `json:"grams" binding:"required"`
}
