package service

import (
	"meal-tracker/auth-service/internal/dto"
	"meal-tracker/auth-service/internal/model"
	"meal-tracker/auth-service/internal/repository"
	"meal-tracker/auth-service/internal/utils"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(req dto.RegisterRequest) (*model.User, error) {

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        req.Email,
		PasswordHash: hash,
		Name:         req.Name,
	}

	err = s.repo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(req dto.LoginRequest, jwtSecret string) (string, error) {

	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return "", err
	}

	err = utils.CheckPassword(req.Password, user.PasswordHash)
	if err != nil {
		return "", err
	}

	token, err := utils.GenerateToken(user.ID, jwtSecret)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) GetUserByEmail(email string) (*model.User, error) {
	return s.repo.GetByEmail(email)
}

func (s *AuthService) GetUser(id int64) (*model.User, error) {
	return s.repo.GetByID(id)
}
