package service

import (
	"context"

	"meal-tracker/catalog-service/internal/dto"
	"meal-tracker/catalog-service/internal/model"
	"meal-tracker/catalog-service/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, req dto.CreateProductRequest) (*model.Product, error) {
	product := &model.Product{
		Name:         req.Name,
		Category:     req.Category,
		Calories100g: req.Calories100g,
		Protein100g:  req.Protein100g,
		Fat100g:      req.Fat100g,
		Carbs100g:    req.Carbs100g,
	}

	err := s.repo.Create(ctx, product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) SearchByName(ctx context.Context, query string) ([]model.Product, error) {
	return s.repo.SearchByName(ctx, query)
}
