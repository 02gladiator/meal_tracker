package repository

import (
	"meal-tracker/meal-service/internal/model"

	"github.com/jmoiron/sqlx"
)

type MealRepository struct {
	db *sqlx.DB
}

func NewMealRepository(db *sqlx.DB) *MealRepository {
	return &MealRepository{db: db}
}

func (r *MealRepository) Create(meal *model.Meal) error {

	query := `
	INSERT INTO meals (user_id, meal_date, type)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		meal.UserID,
		meal.MealDate,
		meal.Type,
	).Scan(&meal.ID, &meal.CreatedAt)
}

func (r *MealRepository) GetByUserAndDate(userID int64, date string) ([]model.Meal, error) {

	query := `
	SELECT id, user_id, meal_date, type, created_at
	FROM meals
	WHERE user_id=$1 AND meal_date=$2
	ORDER BY id
	`

	var meals []model.Meal

	err := r.db.Select(&meals, query, userID, date)

	return meals, err
}

func (r *MealRepository) GetByID(id int64) (*model.Meal, error) {

	query := `
	SELECT *
	FROM meals
	WHERE id = $1
	`

	var meal model.Meal

	err := r.db.Get(&meal, query, id)
	if err != nil {
		return nil, err
	}

	return &meal, nil
}

func (r *MealRepository) Delete(id int64) error {

	query := `DELETE FROM meals WHERE id = $1`

	_, err := r.db.Exec(query, id)
	return err
}
