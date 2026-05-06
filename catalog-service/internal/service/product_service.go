package service

import (
	"context"
	"log"

	"meal-tracker/catalog-service/internal/cache"
	"meal-tracker/catalog-service/internal/dto"
	"meal-tracker/catalog-service/internal/model"
	"meal-tracker/catalog-service/internal/repository"
)

type ProductService struct {
	repo  *repository.ProductRepository
	cache cache.ProductCache
}

func NewProductService(repo *repository.ProductRepository, cache cache.ProductCache) *ProductService {
	return &ProductService{
		repo:  repo,
		cache: cache,
	}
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
	if s.cache != nil {
		product, hit, err := s.cache.GetProduct(ctx, id)
		if err != nil {
			log.Printf("redis get cache error: %v", err)
		} else if hit {
			return product, nil
		}
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if err := s.cache.SetProduct(ctx, product); err != nil {
			log.Printf("redis set cache error: %v", err)
		}
	}

	return product, nil
}

func (s *ProductService) SearchByName(ctx context.Context, query string) ([]model.Product, error) {
	return s.repo.SearchByName(ctx, query)
}
