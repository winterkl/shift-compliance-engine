package string_utils

import (
	"strconv"
	"strings"
)

func BuildString(str1, str2 string) string {
	var builder strings.Builder
	builder.Grow(len(str1) + len(str2))
	builder.WriteString(str1)
	builder.WriteString(str2)
	return builder.String()
}

func FormatFloatComma(f float64, fmt byte, prec int, bitSize int) string {
	return strings.Replace(
		strconv.FormatFloat(f, fmt, prec, bitSize),
		".", ",", 1,
	)
}
