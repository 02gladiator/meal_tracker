package service

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidMealType = errors.New("invalid meal type")
	ErrInvalidGrams    = errors.New("grams must be greater than 0")
	ErrInvalidGoal     = errors.New("all goal values must be greater than 0")
)
