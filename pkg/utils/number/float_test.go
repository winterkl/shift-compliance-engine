package number_utils

import "testing"

func TestHasPrecision(t *testing.T) {
	testCases := []struct {
		value     float64
		precision int
		expected  bool
		name      string
	}{
		{value: 1.0, precision: 0, expected: true, name: "Integer, precision 0"}, // It has a .
		{value: 1.1, precision: 1, expected: true, name: "One decimal place, precision 1"},
		{value: 1.11, precision: 2, expected: true, name: "Two decimal places, precision 2"},
		{value: 1.111, precision: 3, expected: true, name: "Three decimal places, precision 3"},
		{value: 10.5, precision: 1, expected: true, name: "10.5, precision 1"},
		{value: 10.55, precision: 2, expected: true, name: "10.55, precision 2"},
		{value: 10.55, precision: 4, expected: true, name: "10.55, precision 2"},
		{value: 100, precision: 0, expected: true, name: "100, precision 0"},
		{value: 100.0, precision: 0, expected: true, name: "100.0, precision 0"},
		{value: -5.2, precision: 1, expected: true, name: "-5.2, precision 1"},
		{value: 0.0, precision: 0, expected: true, name: "0.0, precision 0"},
		{value: 0.1, precision: 1, expected: true, name: "0.1, precision 1"},
		{value: -0.1, precision: 1, expected: true, name: "-0.1, precision 1"},
		{value: 1.00, precision: 1, expected: true, name: "1.00, precision 1"},
		{value: 1.00, precision: 0, expected: true, name: "1.00, precision 0"},
		// Test cases that should return false
		{value: 1.1, precision: 0, expected: false, name: "1.1, precision 0 (should be false)"},
		{value: 1.11, precision: 1, expected: false, name: "1.11, precision 1 (should be false)"},
		{value: 1.0, precision: 2, expected: true, name: "1.0, precision 1 (should be true)"},
		{value: 1, precision: 2, expected: true, name: "1, precision 1 (should be true)"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := HasPrecision(tc.value, tc.precision)
			if actual != tc.expected {
				t.Errorf("CountDecimalPlaces(%f, %d): expected %v, got %v", tc.value, tc.precision, tc.expected, actual)
			}
		})
	}
}
