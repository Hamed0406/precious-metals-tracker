package models

// Holding represents how much metal the user owns
type Holding struct {
	ID       int64   `json:"id"`
	Metal    string  `json:"metal"`     // gold, silver
	WeightGr float64 `json:"weight_gr"` // grams owned
}

