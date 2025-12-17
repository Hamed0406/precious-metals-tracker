package models

// Metal represents a supported precious metal
type Metal struct {
	Code string `json:"code"` // gold, silver, platinum
	Name string `json:"name"` // Human readable name
}

