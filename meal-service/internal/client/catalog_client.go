package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Product struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Calories100g float64 `json:"calories_100g"`
	Protein100g  float64 `json:"protein_100g"`
	Fat100g      float64 `json:"fat_100g"`
	Carbs100g    float64 `json:"carbs_100g"`
}

type CatalogClient struct {
	baseURL string
}

func NewCatalogClient(baseURL string) *CatalogClient {
	return &CatalogClient{baseURL: baseURL}
}

func (c *CatalogClient) GetProductByID(id string) (*Product, error) {
	url := fmt.Sprintf("%s/products/%s", c.baseURL, id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("product not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog service returned status %d", resp.StatusCode)
	}

	var product Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, err
	}

	return &product, nil
}
