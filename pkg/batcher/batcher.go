package batcher

import "github.com/samber/lo"

func MakeBatches[T any](collection []T, size int) [][]T {
	if len(collection) == 0 {
		return nil
	}

	if size == 0 {
		return [][]T{collection}
	}

	return lo.Chunk(collection, size)
}
