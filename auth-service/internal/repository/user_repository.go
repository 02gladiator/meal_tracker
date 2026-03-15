package repository

import (
	"meal-tracker/auth-service/internal/model"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {

	query := `
	INSERT INTO users (email, password_hash, name)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	return r.db.QueryRow(
		query,
		user.Email,
		user.PasswordHash,
		user.Name,
	).Scan(&user.ID)
}

func (r *UserRepository) GetByEmail(email string) (*model.User, error) {

	var user model.User

	query := `
	SELECT id, email, password_hash, name, created_at
	FROM users
	WHERE email=$1
	`

	err := r.db.Get(&user, query, email)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {

	var user model.User

	query := `
	SELECT id, email, password_hash, name, created_at
	FROM users
	WHERE id=$1
	`

	err := r.db.Get(&user, query, id)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
