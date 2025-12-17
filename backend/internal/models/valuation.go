package models

// Valuation represents the calculated value of a holding
type Valuation struct {
	Metal       string  `json:"metal"`
	WeightGr    float64 `json:"weight_gr"`
	PricePerGr  float64 `json:"price_per_gr"`
	TotalValue  float64 `json:"total_value"`
	Currency    string  `json:"currency"` // SEK
}

