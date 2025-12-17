package models

import (
	"testing"
	"time"
)

func TestMetalPriceFields(t *testing.T) {
	now := time.Now()

	price := MetalPrice{
		ID:        1,
		Metal:     "gold",
		PriceSEK:  745.50,
		Source:    "test",
		CreatedAt: now,
	}

	if price.Metal != "gold" {
		t.Errorf("expected metal 'gold', got '%s'", price.Metal)
	}

	if price.PriceSEK <= 0 {
		t.Errorf("expected price > 0, got %f", price.PriceSEK)
	}

	if price.Source == "" {
		t.Error("expected source to be set")
	}

	if price.CreatedAt != now {
		t.Error("created time mismatch")
	}
}

