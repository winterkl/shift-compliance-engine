package reflect_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetObjectName_DifferentTypes(t *testing.T) {

	type SampleStruct struct{}

	tests := []struct {
		name   string
		object interface{}
		want   string
	}{
		{
			name:   "Struct by value",
			object: SampleStruct{},
			want:   "SampleStruct",
		},
		{
			name:   "Struct by pointer",
			object: &SampleStruct{},
			want:   "SampleStruct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetObjectName(tt.object)
			assert.Equal(t, tt.want, got)
		})
	}
}
