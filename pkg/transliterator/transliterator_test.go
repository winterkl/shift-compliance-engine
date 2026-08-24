package transliterator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTransliterate(t *testing.T) {

	tr := New()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Cyrillic to latin",
			input: "Привет",
			want:  "Privet",
		},
		{
			name:  "Empty string",
			input: "",
			want:  "",
		},
		{
			name:  "Already latin",
			input: "Hello",
			want:  "Hello",
		},
		{
			name:  "Mixed cyrillic and latin",
			input: "Привет World",
			want:  "Privet World",
		},
		{
			name:  "Numbers and punctuation",
			input: "123! test",
			want:  "123! test",
		},
		{
			name:  "Full russian phrase",
			input: "Кузин Александр Иванович",
			want:  "Kuzin Aleksandr Ivanovich",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tr.Transliterate(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}
