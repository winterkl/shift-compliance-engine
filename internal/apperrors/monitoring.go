package apperrors

import "fmt"

type UnknownPeriodDuration struct {
	Value int
}

func (e *UnknownPeriodDuration) Error() string {
	return fmt.Sprintf("Задан неизвестный интервал: %v", e.Value)
}

type UnknownScheduleDiffStatus struct{}

func (e *UnknownScheduleDiffStatus) Error() string {
	return "Задан неизвестный статус согласования расхождения"
}

type UnknownAbsenceReasonStatus struct{}

func (e *UnknownAbsenceReasonStatus) Error() string {
	return "Задана неизвестная причина отсутствия оператора"
}

type OperatorAbsenceNotExists struct {
	ID int
}

func (e *OperatorAbsenceNotExists) Error() string {
	return fmt.Sprintf("Невыход оператора с ID = %v не существует", e.ID)
}
