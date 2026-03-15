package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"meal-tracker/analytics-service/internal/dto"
)

type MealClient struct {
	baseURL string
}

func NewMealClient(baseURL string) *MealClient {
	return &MealClient{baseURL: baseURL}
}

func (c *MealClient) GetDailySummary(date string, authHeader string) (*dto.MealSummaryResponse, error) {
	endpoint := fmt.Sprintf("%s/summary/daily?date=%s", c.baseURL, url.QueryEscape(date))

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", authHeader)

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("summary not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("meal service returned status %d", resp.StatusCode)
	}

	var summary dto.MealSummaryResponse
	if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
		return nil, err
	}

	return &summary, nil
}
