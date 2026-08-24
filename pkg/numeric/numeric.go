package numeric

import "math"

func RoundFloatToFixed(number float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(number*ratio) / ratio
}
