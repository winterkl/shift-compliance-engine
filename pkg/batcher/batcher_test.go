package batcher

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_MakeBatches(t *testing.T) {

	testCases := []struct {
		name  string
		slice []int
		size  int
		want  [][]int
	}{
		{
			name:  "Empty slice",
			slice: []int{},
			size:  2,
			want:  nil,
		},
		{
			name:  "Zero size",
			slice: []int{1, 2, 3, 4, 5},
			size:  0,
			want:  [][]int{{1, 2, 3, 4, 5}},
		},
		{
			name:  "Even Split",
			slice: []int{1, 2, 3, 4, 5, 6},
			size:  2,
			want:  [][]int{{1, 2}, {3, 4}, {5, 6}},
		},
		{
			name:  "Uneven Split",
			slice: []int{1, 2, 3, 4, 5},
			size:  2,
			want:  [][]int{{1, 2}, {3, 4}, {5}},
		},
		{
			name:  "Size Larger Than Slice",
			slice: []int{1, 2, 3},
			size:  10,
			want:  [][]int{{1, 2, 3}},
		},
		{
			name:  "Size Equal To Slice",
			slice: []int{1, 2, 3},
			size:  3,
			want:  [][]int{{1, 2, 3}},
		},
		{
			name:  "SingleElement",
			slice: []int{1},
			size:  1,
			want:  [][]int{{1}},
		},
		{
			name:  "Size One",
			slice: []int{1, 2, 3, 4, 5},
			size:  1,
			want:  [][]int{{1}, {2}, {3}, {4}, {5}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := MakeBatches(tc.slice, tc.size)
			assert.Equal(t, tc.want, actual)
		})
	}
}
