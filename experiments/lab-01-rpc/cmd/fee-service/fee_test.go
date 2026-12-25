package main

import "testing"

func TestCalculateFee(t *testing.T) {
	tests := []struct {
		name         string
		amountMinor  int64
		expectedFees int64
	}{
		{"one hundred pounds", 10000, 100},
		{"fifty pounds", 5000, 50},
		{"one pound", 100, 1},
		{"round down", 199, 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := calculateFee(test.amountMinor)

			if actual != test.expectedFees {
				t.Errorf("expected %d, got %d", test.expectedFees, actual)
			}
		})
	}
}
