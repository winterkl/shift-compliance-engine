package number_utils

import (
	"strconv"
	"strings"
)

// HasPrecision проверяет, что число value имеет precision знаков после запятой
func HasPrecision(value float64, precision int) bool {
	// 1. Преобразуем float64 в строку.
	strValue := strconv.FormatFloat(value, 'f', -1, 64) // Используем %f для стандартного представления

	// 2. Проверяем, содержит ли строка десятичный разделитель.
	if !strings.Contains(strValue, ".") {
		// Если нет разделителя, это целое число.
		return true
	}

	// 3. Разбиваем строку на две части по десятичному разделителю.
	parts := strings.Split(strValue, ".")

	return len(parts[1]) <= precision
}
