package main

import "testing"

func TestDivide(t *testing.T) {
	res, err := Divide(10, 2)
	if err != nil || res != 5 {
		t.Errorf("Expected 5, got %.2f (err: %v)", res, err)
	}

	if _, err := Divide(10, 0); err == nil {
		t.Error("Expected division by zero error, got nil")
	}
}

func TestSafeSqrt(t *testing.T) {
	res, err := SafeSqrt(25)
	if err != nil || res != 5 {
		t.Errorf("Expected 5, got %.2f (err: %v)", res, err)
	}

	if _, err := SafeSqrt(-4); err == nil {
		t.Error("Expected negative square root error, got nil")
	}
}

func TestValidateName(t *testing.T) {
	res, err := ValidateName("  Naman  ")
	if err != nil || res != "Naman" {
		t.Errorf("Expected 'Naman', got %q (err: %v)", res, err)
	}

	if _, err := ValidateName("   "); err == nil {
		t.Error("Expected empty name error, got nil")
	}
}
