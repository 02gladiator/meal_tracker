package dto

type ProgressPercent struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Fat      float64 `json:"fat"`
	Carbs    float64 `json:"carbs"`
}

type AnalyticsResponse struct {
	Date            string           `json:"date"`
	Actual          MacroSummary     `json:"actual"`
	Goal            *MacroSummary    `json:"goal,omitempty"`
	Remaining       *MacroSummary    `json:"remaining,omitempty"`
	Progress        *ProgressPercent `json:"progress_percent,omitempty"`
	Recommendations []string         `json:"recommendations,omitempty"`
}
