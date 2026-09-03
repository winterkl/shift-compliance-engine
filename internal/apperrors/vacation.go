package apperrors

import "fmt"

type MinTransferLimit struct {
	Field string
}

func (e *MinTransferLimit) Error() string {
	return fmt.Sprintf("Значение %v не может быть меньше 14 дней", e.Field)
}

type MaxAlternativeSearchWeeks struct {
	Field string
}

func (e *MaxAlternativeSearchWeeks) Error() string {
	return fmt.Sprintf("Значение %v не может быть больше 4 недель", e.Field)
}

type VacationCheckSettingsError struct {
	Text string
}

func (e *VacationCheckSettingsError) Error() string {
	return e.Text
}

type LackWorkedDay struct {
	Count int
}

func (e *LackWorkedDay) Error() string {
	return fmt.Sprintf("Вы не можете подать отпуск, не отработав %d дней", e.Count)
}

type PeriodOutputForEmploymentDate struct{}

func (e *PeriodOutputForEmploymentDate) Error() string {
	return "Период должен быть в пределах года планирования"
}
