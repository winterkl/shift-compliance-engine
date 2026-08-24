package math_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalcMedian_Float64(t *testing.T) {

	tests := []struct {
		name string
		data []float64
		want float64
	}{
		{
			name: "Odd count - returns middle element",
			data: []float64{3, 1, 4, 1, 5},
			want: 3,
		},
		{
			name: "Even count - returns avg of two middle elements",
			data: []float64{3, 2, 4, 1},
			want: 2.5,
		},
		{
			name: "Single element",
			data: []float64{42},
			want: 42,
		},
		{
			name: "Two elements",
			data: []float64{10, 20},
			want: 15,
		},
		{
			name: "Already sorted",
			data: []float64{1, 2, 3, 4, 5},
			want: 3,
		},
		{
			name: "Negative numbers",
			data: []float64{-5, -3, -1, -4, -2},
			want: -3,
		},
		{
			name: "Zeros",
			data: []float64{0, 0, 0},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Save original order to verify source slice is not mutated
			original := make([]float64, len(tt.data))
			copy(original, tt.data)

			got := CalcMedian(tt.data)
			assert.InDelta(t, tt.want, got, 1e-9)

			// source slice must remain unchanged
			assert.Equal(t, original, tt.data, "source slice must not be mutated")
		})
	}
}

func TestCalcMedian_Int(t *testing.T) {

	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Odd count",
			data: []int{1, 3, 2},
			want: 2,
		},
		{
			name: "Even count - avg of two middle",
			data: []int{1, 4, 3, 2},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcMedian(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSum_Int(t *testing.T) {

	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Positive numbers",
			data: []int{1, 2, 3, 4, 5},
			want: 15,
		},
		{
			name: "Empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "Single element",
			data: []int{7},
			want: 7,
		},
		{
			name: "Negative numbers",
			data: []int{-1, -2, -3},
			want: -6,
		},
		{
			name: "Mixed positive and negative",
			data: []int{10, -5, 3},
			want: 8,
		},
		{
			name: "Zeros",
			data: []int{0, 0, 0},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Sum(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSum_Float64(t *testing.T) {

	tests := []struct {
		name string
		data []float64
		want float64
	}{
		{
			name: "Positive floats",
			data: []float64{1.1, 2.2, 3.3},
			want: 6.6,
		},
		{
			name: "Negative floats",
			data: []float64{-1.2, -2.4, -3.2},
			want: -6.8,
		},
		{
			name: "Mixed positive and negative",
			data: []float64{10.6, -5.2, 3.3},
			want: 8.7,
		},
		{
			name: "Empty slice",
			data: []float64{},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Sum(tt.data)
			assert.InDelta(t, tt.want, got, 1e-9)
		})
	}
}

func TestRoundToNearest60(t *testing.T) {

	tests := []struct {
		name string
		n    int
		want int
	}{
		{
			name: "Exactly 0",
			n:    0,
			want: 0,
		},
		{
			name: "Exactly 60",
			n:    60,
			want: 60,
		},
		{
			name: "Exactly 120",
			n:    120,
			want: 120,
		},
		{
			name: "Rounds 29 to 0",
			n:    29,
			want: 0,
		},
		{
			name: "Rounds 30 to 60",
			n:    30,
			want: 60,
		},
		{
			name: "Rounds 31 to 60",
			n:    31,
			want: 60,
		},
		{
			name: "Rounds 89 to 60",
			n:    89,
			want: 60,
		},
		{
			name: "Rounds 90 to 120",
			n:    90,
			want: 120,
		},
		{
			name: "Rounds 45 to 60",
			n:    45,
			want: 60,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RoundToNearest60[int](tt.n)
			assert.Equal(t, tt.want, got)
		})
	}
}
