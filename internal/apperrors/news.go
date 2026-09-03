package apperrors

import "fmt"

type NewsNotFound struct {
	ID int
}

func (e *NewsNotFound) Error() string {
	return fmt.Sprintf("Новость с ID: %d не найдена", e.ID)
}

type NewsEmployeeNotFound struct {
}

func (e *NewsEmployeeNotFound) Error() string {
	return "Нельзя сохранить: нет получателей по выбранным фильтрам"
}
