package iterator_utils

import (
	"iter"
)

func NewSeq2[T any](data [][]T) iter.Seq2[int, []T] {
	return func(yield func(int, []T) bool) {
		for ix, row := range data {
			if !yield(ix, row) {
				return
			}
		}
	}
}
