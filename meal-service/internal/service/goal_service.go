package service

import (
	"meal-tracker/meal-service/internal/dto"
	"meal-tracker/meal-service/internal/model"
	"meal-tracker/meal-service/internal/repository"
)

type GoalService struct {
	repo *repository.GoalRepository
}

func NewGoalService(repo *repository.GoalRepository) *GoalService {
	return &GoalService{repo: repo}
}

func (s *GoalService) Set(userID int64, req dto.SetGoalRequest) (*model.NutritionGoal, error) {

	if req.DailyCalories <= 0 || req.DailyProtein <= 0 || req.DailyFat <= 0 || req.DailyCarbs <= 0 {
		return nil, ErrInvalidGoal
	}

	goal := &model.NutritionGoal{
		UserID:        userID,
		DailyCalories: req.DailyCalories,
		DailyProtein:  req.DailyProtein,
		DailyFat:      req.DailyFat,
		DailyCarbs:    req.DailyCarbs,
	}

	err := s.repo.Upsert(goal)
	if err != nil {
		return nil, err
	}

	return goal, nil
}

func (s *GoalService) Get(userID int64) (*model.NutritionGoal, error) {
	return s.repo.GetByUserID(userID)
}
