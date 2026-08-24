package number_utils

import "github.com/winterkl/shift-compliance-engine/pkg/numeric"

func Sum[T int | float64](numbers []T) T {

	var sum T
	for ix := range numbers {
		sum += numbers[ix]
	}

	return sum

}

func Avg[T int | float64](numbers []T, precision int) float64 {

	if len(numbers) == 0 {
		return 0
	}

	avg := float64(Sum(numbers)) / float64(len(numbers))
	return numeric.RoundFloatToFixed(avg, precision)
}
