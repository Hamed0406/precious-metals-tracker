package models

import "time"

// MetalPrice represents the price of a precious metal at a specific time
type MetalPrice struct {
	ID        int64     `json:"id"`
	Metal     string    `json:"metal"`      // gold, silver, platinum
	PriceSEK  float64   `json:"price_sek"`  // price per gram in SEK
	Source    string    `json:"source"`     // api name or manual
	CreatedAt time.Time `json:"created_at"` // when price was recorded
}

