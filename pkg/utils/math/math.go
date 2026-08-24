package math_utils

import (
	"math"
	"slices"
)

func CalcMedian[T int | float64](data []T) T {

	// Сортируем копию оригинального среза
	// Чтобы не нарушить порядок данных исходного среза
	copiedSlice := make([]T, len(data))
	copy(copiedSlice, data)

	// Сортировка значений по возрастанию
	slices.Sort(copiedSlice)
	length := len(copiedSlice)

	// Среднее значение двух показателей посередине
	if length%2 == 0 {
		middle := length / 2
		return (copiedSlice[middle-1] + copiedSlice[middle]) / 2
	}

	// Серединное значение
	return copiedSlice[length/2]
}

func Sum[T int | float64](data []T) T {

	var sum T
	for _, vl := range data {
		sum += vl
	}
	return sum
}

func RoundToNearest60[T int](n int) T {
	return T(math.Round(float64(n)/60) * 60)
}
