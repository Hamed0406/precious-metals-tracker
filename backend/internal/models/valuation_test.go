package models

import "testing"

func TestValuationCalculation(t *testing.T) {
	v := Valuation{
		Metal:      "silver",
		WeightGr:   100,
		PricePerGr: 8.5,
		Currency:   "SEK",
	}

	v.TotalValue = v.WeightGr * v.PricePerGr

	if v.TotalValue != 850 {
		t.Errorf("expected total value 850, got %f", v.TotalValue)
	}
}

