package models

import "testing"

func TestHoldingFields(t *testing.T) {
	h := Holding{
		ID:       1,
		Metal:    "silver",
		WeightGr: 250.0,
	}

	if h.Metal == "" {
		t.Error("metal should not be empty")
	}

	if h.WeightGr <= 0 {
		t.Errorf("weight must be positive, got %f", h.WeightGr)
	}
}

