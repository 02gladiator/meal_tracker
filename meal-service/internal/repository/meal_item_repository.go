package repository

import (
	"meal-tracker/meal-service/internal/model"

	"github.com/jmoiron/sqlx"
)

type MealItemRepository struct {
	db *sqlx.DB
}

func NewMealItemRepository(db *sqlx.DB) *MealItemRepository {
	return &MealItemRepository{db: db}
}

func (r *MealItemRepository) Create(item *model.MealItem) error {

	query := `
	INSERT INTO meal_items
	(meal_id, product_id, product_name, grams, calories, protein, fat, carbs)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		item.MealID,
		item.ProductID,
		item.ProductName,
		item.Grams,
		item.Calories,
		item.Protein,
		item.Fat,
		item.Carbs,
	).Scan(&item.ID, &item.CreatedAt)
}

func (r *MealItemRepository) GetByMealID(mealID int64) ([]model.MealItem, error) {

	query := `
	SELECT *
	FROM meal_items
	WHERE meal_id=$1
	`

	var items []model.MealItem

	err := r.db.Select(&items, query, mealID)

	return items, err
}

func (r *MealItemRepository) GetByUserAndDate(userID int64, date string) ([]model.MealItem, error) {

	query := `
	SELECT mi.id, mi.meal_id, mi.product_id, mi.product_name, mi.grams,
	       mi.calories, mi.protein, mi.fat, mi.carbs, mi.created_at
	FROM meal_items mi
	JOIN meals m ON mi.meal_id = m.id
	WHERE m.user_id = $1 AND m.meal_date = $2
	`

	var items []model.MealItem

	err := r.db.Select(&items, query, userID, date)

	return items, err
}

func (r *MealItemRepository) GetByID(id int64) (*model.MealItem, error) {

	query := `
	SELECT *
	FROM meal_items
	WHERE id = $1
	`

	var item model.MealItem

	err := r.db.Get(&item, query, id)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *MealItemRepository) Delete(id int64) error {

	query := `DELETE FROM meal_items WHERE id = $1`

	_, err := r.db.Exec(query, id)
	return err
}
