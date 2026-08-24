package converter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBytesToMegabytes(t *testing.T) {

	const epsilon = 1e-9

	type args struct {
		bytes int64
	}
	tests := []struct {
		name     string
		args     args
		expected float64
	}{
		{
			name: "0 байт",
			args: args{
				bytes: 0,
			},
			expected: 0.0,
		},
		{
			name: "Exactly 1 MB",
			args: args{
				bytes: 1 << 20,
			},
			expected: 1.0,
		},
		{
			name: "Exactly 10 MB",
			args: args{
				bytes: 10 << 20,
			},
			expected: 10.0,
		},
		{
			name: "Half a MB (512 KB)",
			args: args{
				bytes: (1 << 20) / 2,
			},
			expected: 0.5,
		},
	}

	// Запускаем тест-кейсы в цикле
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := BytesToMegabytes(tt.args.bytes)

			// Сравниваем float64 с допустимой погрешностью (epsilon)
			// Прямое сравнение чисел с плавающей точкой в программировании небезопасно
			assert.InDelta(t, tt.expected, result, epsilon)
		})
	}
}
