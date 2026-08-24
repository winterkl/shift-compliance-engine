package numeric

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundFloatToFixed(t *testing.T) {

	tests := []struct {
		name      string
		number    float64
		precision int
		want      float64
	}{
		{
			name:      "Precision 0 rounds down",
			number:    3.4,
			precision: 0,
			want:      3,
		},
		{
			name:      "Precision 0 rounds up",
			number:    3.5,
			precision: 0,
			want:      4,
		},
		{
			name:      "Precision 2",
			number:    3.14159,
			precision: 2,
			want:      3.14,
		},
		{
			name:      "Precision 2 rounds up",
			number:    3.145,
			precision: 2,
			want:      3.15,
		},
		{
			name:      "Negative number precision 1",
			number:    -2.55,
			precision: 1,
			want:      -2.6,
		},
		{
			name:      "Zero",
			number:    0,
			precision: 3,
			want:      0,
		},
		{
			name:      "Precision 1",
			number:    1.25,
			precision: 1,
			want:      1.3,
		},
		{
			name:      "Large precision - no rounding",
			number:    1.123456,
			precision: 6,
			want:      1.123456,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RoundFloatToFixed(tt.number, tt.precision)
			assert.Equal(t, tt.want, got)
		})
	}
}
