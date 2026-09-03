package apperrors

import (
	"fmt"
	"strings"
)

type UncorrectedCsvHeader struct {
	Columns []string
}

func (e *UncorrectedCsvHeader) Error() string {
	return fmt.Sprintf("Не заданы обязательные столбцы: %s", strings.Join(e.Columns, ", "))
}

type MatchError struct {
	RowNumber int
}

func (e *MatchError) Error() string {
	return fmt.Sprintf("Строка №%v: найдено пустое значение", e.RowNumber)
}
