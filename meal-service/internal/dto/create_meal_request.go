package dto

type CreateMealRequest struct {
	Date string `json:"date" binding:"required"`
	Type string `json:"type" binding:"required"`
}
