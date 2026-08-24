package string_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildString(t *testing.T) {

	tests := []struct {
		name string
		str1 string
		str2 string
		want string
	}{
		{
			name: "Two non-empty strings",
			str1: "Hello, ",
			str2: "World!",
			want: "Hello, World!",
		},
		{
			name: "First string empty",
			str1: "",
			str2: "World",
			want: "World",
		},
		{
			name: "Second string empty",
			str1: "Hello",
			str2: "",
			want: "Hello",
		},
		{
			name: "Both empty",
			str1: "",
			str2: "",
			want: "",
		},
		{
			name: "Unicode strings",
			str1: "Привет, ",
			str2: "мир! 🙂",
			want: "Привет, мир! 🙂",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildString(tt.str1, tt.str2)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFormatFloatComma(t *testing.T) {
	tests := []struct {
		name    string
		f       float64
		fmt     byte
		prec    int
		bitSize int
		want    string
	}{
		{
			name:    "Integer value",
			f:       3.0,
			fmt:     'f',
			prec:    2,
			bitSize: 64,
			want:    "3,00",
		},
		{
			name:    "Float value",
			f:       3.14,
			fmt:     'f',
			prec:    2,
			bitSize: 64,
			want:    "3,14",
		},
		{
			name:    "Negative float",
			f:       -2.5,
			fmt:     'f',
			prec:    1,
			bitSize: 64,
			want:    "-2,5",
		},
		{
			name:    "Zero value",
			f:       0.0,
			fmt:     'f',
			prec:    2,
			bitSize: 64,
			want:    "0,00",
		},
		{
			name:    "High precision",
			f:       1.23456,
			fmt:     'f',
			prec:    4,
			bitSize: 64,
			want:    "1,2346",
		},
		{
			name:    "Scientific format",
			f:       12345.6789,
			fmt:     'e',
			prec:    2,
			bitSize: 64,
			want:    "1,23e+04",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatFloatComma(tt.f, tt.fmt, tt.prec, tt.bitSize)
			assert.Equal(t, tt.want, got)
		})
	}
}
