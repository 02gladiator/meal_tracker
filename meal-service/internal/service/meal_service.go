package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"meal-tracker/meal-service/internal/client"
	"meal-tracker/meal-service/internal/event"
	"meal-tracker/meal-service/internal/messaging"
	"time"

	"meal-tracker/meal-service/internal/dto"
	"meal-tracker/meal-service/internal/model"
	"meal-tracker/meal-service/internal/repository"
)

type MealService struct {
	repo       *repository.MealRepository
	itemRepo   *repository.MealItemRepository
	goalRepo   *repository.GoalRepository
	catalogCli *client.CatalogClient
	publisher  messaging.MealPublisher
}

func NewMealService(
	repo *repository.MealRepository,
	itemRepo *repository.MealItemRepository,
	goalRepo *repository.GoalRepository,
	catalogCli *client.CatalogClient,
	publisher messaging.MealPublisher,
) *MealService {
	return &MealService{
		repo:       repo,
		itemRepo:   itemRepo,
		goalRepo:   goalRepo,
		catalogCli: catalogCli,
		publisher:  publisher,
	}
}

func (s *MealService) Create(userID int64, req dto.CreateMealRequest) (*model.Meal, error) {

	if !isValidMealType(req.Type) {
		return nil, ErrInvalidMealType
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, err
	}

	meal := &model.Meal{
		UserID:   userID,
		MealDate: date,
		Type:     req.Type,
	}

	err = s.repo.Create(meal)
	if err != nil {
		return nil, err
	}

	if s.publisher != nil {
		msg := event.MealCreated{
			EventType: "meal_created",
			MealID:    meal.ID,
			UserID:    meal.UserID,
			Date:      meal.MealDate.Format("2006-01-02"),
			Type:      meal.Type,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}

		if err := s.publisher.PublishMealCreated(context.Background(), msg); err != nil {
			// For MVP we keep the main API flow stable even if broker is temporarily unavailable.
			log.Printf("publish meal_created failed: %v", err)
		}
	}

	return meal, nil
}

func (s *MealService) AddItem(userID int64, mealID int64, req dto.AddMealItemRequest) (*model.MealItem, error) {

	meal, err := s.repo.GetByID(mealID)
	if err != nil {
		return nil, ErrNotFound
	}

	if meal.UserID != userID {
		return nil, ErrForbidden
	}

	if req.Grams <= 0 {
		return nil, ErrInvalidGrams
	}

	product, err := s.catalogCli.GetProductByID(req.ProductID)
	if err != nil {
		if err.Error() == "product not found" {
			return nil, ErrNotFound
		}
		return nil, err
	}

	factor := req.Grams / 100

	item := &model.MealItem{
		MealID:      mealID,
		ProductID:   product.ID,
		ProductName: product.Name,
		Grams:       req.Grams,
		Calories:    round(product.Calories100g * factor),
		Protein:     round(product.Protein100g * factor),
		Fat:         round(product.Fat100g * factor),
		Carbs:       round(product.Carbs100g * factor),
	}

	err = s.itemRepo.Create(item)
	if err != nil {
		return nil, err
	}

	if s.publisher != nil {
		msg := event.MealItemAdded{
			EventType:   "meal_item_added",
			MealID:      meal.ID,
			ItemID:      item.ID,
			UserID:      meal.UserID,
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			Grams:       item.Grams,
			Calories:    item.Calories,
			Protein:     item.Protein,
			Fat:         item.Fat,
			Carbs:       item.Carbs,
			CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		}

		if err := s.publisher.PublishMealItemAdded(context.Background(), msg); err != nil {
			log.Printf("publish meal_item_added failed: %v", err)
		}
	}

	return item, nil
}

func (s *MealService) GetMeals(userID int64, date string) ([]dto.MealResponse, error) {

	meals, err := s.repo.GetByUserAndDate(userID, date)
	if err != nil {
		return nil, err
	}

	var result []dto.MealResponse

	for _, meal := range meals {

		items, err := s.itemRepo.GetByMealID(meal.ID)
		if err != nil {
			return nil, err
		}

		var itemResponses []dto.MealItemResponse

		for _, item := range items {

			itemResponses = append(itemResponses, dto.MealItemResponse{
				ID:          item.ID,
				ProductName: item.ProductName,
				Grams:       item.Grams,
				Calories:    item.Calories,
				Protein:     item.Protein,
				Fat:         item.Fat,
				Carbs:       item.Carbs,
			})
		}

		result = append(result, dto.MealResponse{
			ID:       meal.ID,
			Type:     meal.Type,
			MealDate: meal.MealDate.Format("2006-01-02"),
			Items:    itemResponses,
		})
	}

	return result, nil
}

func (s *MealService) GetDailySummary(userID int64, date string) (*dto.DailySummaryDetailedResponse, error) {

	items, err := s.itemRepo.GetByUserAndDate(userID, date)
	if err != nil {
		return nil, err
	}

	summary := &dto.DailySummaryDetailedResponse{
		Date:   date,
		Actual: dto.MacroSummary{},
	}

	for _, item := range items {
		summary.Actual.Calories += item.Calories
		summary.Actual.Protein += item.Protein
		summary.Actual.Fat += item.Fat
		summary.Actual.Carbs += item.Carbs
	}

	goal, err := s.goalRepo.GetByUserID(userID)
	if err == nil {
		summary.Goal = &dto.MacroSummary{
			Calories: goal.DailyCalories,
			Protein:  goal.DailyProtein,
			Fat:      goal.DailyFat,
			Carbs:    goal.DailyCarbs,
		}

		summary.Remaining = &dto.MacroSummary{
			Calories: goal.DailyCalories - summary.Actual.Calories,
			Protein:  goal.DailyProtein - summary.Actual.Protein,
			Fat:      goal.DailyFat - summary.Actual.Fat,
			Carbs:    goal.DailyCarbs - summary.Actual.Carbs,
		}
	}

	return summary, nil
}

func (s *MealService) DeleteItem(userID int64, itemID int64) error {

	item, err := s.itemRepo.GetByID(itemID)
	if err != nil {
		return ErrNotFound
	}

	meal, err := s.repo.GetByID(item.MealID)
	if err != nil {
		return ErrNotFound
	}

	if meal.UserID != userID {
		return ErrForbidden
	}

	return s.itemRepo.Delete(itemID)
}

func (s *MealService) DeleteMeal(userID int64, mealID int64) error {

	meal, err := s.repo.GetByID(mealID)
	if err != nil {
		return err
	}

	if meal.UserID != userID {
		return fmt.Errorf("forbidden")
	}

	return s.repo.Delete(mealID)
}

func round(v float64) float64 {
	return math.Round(v*10) / 10
}

func roundMacro(m *dto.MacroSummary) {

	m.Calories = round(m.Calories)
	m.Protein = round(m.Protein)
	m.Fat = round(m.Fat)
	m.Carbs = round(m.Carbs)

}

func isValidMealType(mealType string) bool {
	switch mealType {
	case "breakfast", "lunch", "dinner", "snack":
		return true
	default:
		return false
	}
}
