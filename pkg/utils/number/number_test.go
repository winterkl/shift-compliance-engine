package number_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSum(t *testing.T) {

	type testCase[T int | float64] struct {
		name    string
		numbers []T
		want    T
	}

	intTests := []testCase[int]{
		{
			name:    "#1",
			numbers: []int{1, 2, 3, 4, 5},
			want:    15,
		},
		{
			name:    "#2",
			numbers: []int{-10, 0, 5},
			want:    -5,
		},
	}

	for _, tt := range intTests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Sum(tt.numbers))
		})
	}

	floatTests := []testCase[float64]{
		{
			name:    "#1",
			numbers: []float64{1.5, 2.4},
			want:    3.9,
		},
		{
			name:    "#2",
			numbers: []float64{-5.3, 0, 5.5},
			want:    0.2,
		},
	}

	for _, tt := range floatTests {
		t.Run(tt.name, func(t *testing.T) {
			assert.InDelta(t, tt.want, Sum(tt.numbers), 1e-9)
		})
	}
}

func TestAvg(t *testing.T) {

	type testCase[T int | float64] struct {
		name      string
		numbers   []T
		precision int
		want      float64
	}

	intTests := []testCase[int]{
		{
			name:      "#1",
			numbers:   []int{1, 2, 3, 4, 5},
			precision: 2,
			want:      3,
		},
		{
			name:      "#2",
			numbers:   []int{-10, 0, 5},
			precision: 2,
			want:      -1.67,
		},
	}

	for _, tt := range intTests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Avg(tt.numbers, tt.precision))
		})
	}

	floatTests := []testCase[float64]{
		{
			name:      "#1",
			numbers:   []float64{1.5, 2.4},
			precision: 2,
			want:      1.95,
		},
		{
			name:      "#2",
			numbers:   []float64{-5.3, 0, 5.5},
			precision: 2,
			want:      0.07,
		},
	}

	for _, tt := range floatTests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Avg(tt.numbers, tt.precision))
		})
	}
}
