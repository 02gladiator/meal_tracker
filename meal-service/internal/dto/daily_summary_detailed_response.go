package dto

type MacroSummary struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Fat      float64 `json:"fat"`
	Carbs    float64 `json:"carbs"`
}

type DailySummaryDetailedResponse struct {
	Date      string        `json:"date"`
	Actual    MacroSummary  `json:"actual"`
	Goal      *MacroSummary `json:"goal,omitempty"`
	Remaining *MacroSummary `json:"remaining,omitempty"`
}
