package models

import "testing"

func TestMetalFields(t *testing.T) {
	m := Metal{
		Code: "gold",
		Name: "Gold",
	}

	if m.Code == "" {
		t.Error("metal code should not be empty")
	}

	if m.Name == "" {
		t.Error("metal name should not be empty")
	}
}

