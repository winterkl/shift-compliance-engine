package iterator_utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSeq2_Basic(t *testing.T) {

	data := [][]int{
		{1, 2, 3},
		{4, 5},
		{6},
	}

	var collected [][]int
	var indexes []int

	for ix, row := range NewSeq2(data) {
		indexes = append(indexes, ix)
		collected = append(collected, row)
	}

	assert.Equal(t, []int{0, 1, 2}, indexes)
	assert.Equal(t, data, collected)
}

func TestNewSeq2_EarlyTermination(t *testing.T) {

	data := [][]int{
		{1, 2, 3},
		{4, 5},
		{6},
	}

	iterator := NewSeq2(data)

	var collected [][]int
	var indexes []int

	iterator(func(ix int, row []int) bool {
		indexes = append(indexes, ix)
		collected = append(collected, row)
		return ix < 1
	})

	assert.Equal(t, []int{0, 1}, indexes)
	assert.Equal(t, data[:2], collected)
}
