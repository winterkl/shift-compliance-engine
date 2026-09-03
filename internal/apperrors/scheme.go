package apperrors

import "fmt"

type SchemeNotFound struct {
	ID int
}

func (e *SchemeNotFound) Error() string {
	return fmt.Sprintf("Схема/смена с ID: %d не найдена", e.ID)
}

type SchemeAlreadyExist struct {
}

func (e *SchemeAlreadyExist) Error() string {
	return fmt.Sprintf("Схема/смена с такими параметрами уже существует!")
}

type SchemeConstraint struct {
	ID int
}

func (e *SchemeConstraint) Error() string {
	return fmt.Sprintf("Схемы с ID: %d не существует", e.ID)
}

type SchemeShiftConstraint struct {
	IDs []int
}

func (e *SchemeShiftConstraint) Error() string {
	return fmt.Sprintf("Смены с ID: %v не существуют", e.IDs)
}

type SchemeIncorrectShiftCounts struct {
}

func (e *SchemeIncorrectShiftCounts) Error() string {
	return fmt.Sprintf("Количество указанных смен должно совпадать с количеством рабочих дней")
}

type SchemeIncorrectShiftOnNormal struct {
}

func (e *SchemeIncorrectShiftOnNormal) Error() string {
	return fmt.Sprintf("Смены при обычной схеме должны быть одинаковыми")
}

type PositionedShiftIncorrect struct {
}

func (e *PositionedShiftIncorrect) Error() string {
	return fmt.Sprintf("Смены не могут пересекаться!")
}

type DailySchemeNotFound struct {
	ID int
}

func (e *DailySchemeNotFound) Error() string {
	return fmt.Sprintf("Схема с ID: %d не найдена", e.ID)
}

type DailySchemeAlreadyExist struct {
}

func (e *DailySchemeAlreadyExist) Error() string {
	return fmt.Sprintf("Схема с такими параметрами уже существует")
}

type DailySchemeIncorrectDayOffs struct {
}

func (e *DailySchemeIncorrectDayOffs) Error() string {
	return fmt.Sprintf("Некорректно указаны выходные")
}

type DailySchemeIncorrectCountDays struct {
}

func (e *DailySchemeIncorrectCountDays) Error() string {
	return fmt.Sprintf("Некорректно указано количество дней")
}

type ShiftNotFound struct {
	ID int
}

func (e *ShiftNotFound) Error() string {
	return fmt.Sprintf("Смена с ID: %d не найдена", e.ID)
}

type ShiftAlreadyExist struct {
}

func (e *ShiftAlreadyExist) Error() string {
	return fmt.Sprintf("Смена с такими параметрами времени уже существует")
}

type ShiftIncorrectDuration struct {
}

func (e *ShiftIncorrectDuration) Error() string {
	return fmt.Sprintf("Некорректно указана продолжительность смены")
}

type ShiftIncorrectTimes struct {
}

func (e *ShiftIncorrectTimes) Error() string {
	return fmt.Sprintf("Время старта или конца смены должно быть кратно 15 минутам")
}

type ProjectSchemeAlreadyExist struct {
}

func (e *ProjectSchemeAlreadyExist) Error() string {
	return fmt.Sprintf("Схема/Смена проекта с такими параметрами уже существует")
}

type ProjectSchemeConstraint struct {
}

func (e *ProjectSchemeConstraint) Error() string {
	return fmt.Sprintf("Схемы/Смены или проекта не существует")
}

type ProjectSchemeIncorrectPercent struct {
	Value int8
}

func (e *ProjectSchemeIncorrectPercent) Error() string {
	return fmt.Sprintf("Значение %d процента использования некорректное, интервал 0-100", e.Value)
}

type ProjectSchemeNotFound struct {
	ID int
}

func (e *ProjectSchemeNotFound) Error() string {
	return fmt.Sprintf("Схема/смена проекта с ID: %d не найдена", e.ID)
}

type EPSIsHead struct {
}

func (e *EPSIsHead) Error() string {
	return fmt.Sprintf("Нельзя удалить главную схему/смену оператора")
}

type EPSUpdateBlocked struct{}

func (e *EPSUpdateBlocked) Error() string {
	return fmt.Sprintf("Нельзя менять схему/смену отключенного проекта")
}
