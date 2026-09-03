package apperrors

import (
	"fmt"
	"strings"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ForecastImportNotFound struct {
	ID int
}

func (e *ForecastImportNotFound) Error() string {
	return fmt.Sprintf("Импорт прогноза с ID: %d не найден", e.ID)
}

type CalculateStaffModeUndefined struct{}

func (e *CalculateStaffModeUndefined) Error() string {
	return fmt.Sprintf("Режим расчета персонала не найден")
}

type ForecastAlreadyLoaded struct{}

func (e *ForecastAlreadyLoaded) Error() string {
	return fmt.Sprintf("Загрузка прогноза была произведена ранее")
}

type FileHeaderColumnNotFound struct {
	Column string
}

func (e *FileHeaderColumnNotFound) Error() string {
	return fmt.Sprintf("Отсутствует параметр %q в шапке таблицы", e.Column)
}

type ForecastImportUnknownCalcType struct{}

func (e *ForecastImportUnknownCalcType) Error() string {
	return "Задана некорректная совокупность заголовков файла"
}

type FileHeaderUnknownColumn struct {
	Column string
}

func (e *FileHeaderUnknownColumn) Error() string {
	return fmt.Sprintf("Неизвестный параметр %q в строке №1", e.Column)
}

type ConvertImpossible struct {
	Column    string
	RowNumber int
	Message   string
}

func (e *ConvertImpossible) Error() string {
	return fmt.Sprintf("Значение параметра %q в строке №%d указано неверно. %s", e.Column, e.RowNumber, e.Message)
}

type NotEnoughDataToCalculate struct {
	Message string
}

func (e *NotEnoughDataToCalculate) Error() string {
	return e.Message + "."
}

type PeriodUpdateAllowRequired struct{}

func (e *PeriodUpdateAllowRequired) Error() string {
	return "Найдены существующие периоды. При необходимости нажмите кнопку «Обновить данные»"
}

type HistoryStatisticNotExists struct {
	Begin time.Time
	End   time.Time
}

func (e *HistoryStatisticNotExists) Error() string {
	strB := e.Begin.Format(time_utils.DateTimeLayout)
	strE := e.End.Format(time_utils.DateTimeLayout)

	return fmt.Sprintf("Историческая статистика за период '%s - %s' не найдена", strB, strE)
}

type ProfileExportUnknownModeError struct {
	Mode int
}

func (e *ProfileExportUnknownModeError) Error() string {
	return fmt.Sprintf("[MODE=%v] Задан неизвестный режим экспорта профиля", e.Mode)
}

type ForecastForecastNotFound struct {
	ID int
}

func (e *ForecastForecastNotFound) Error() string {
	return fmt.Sprintf("Прогноз с ID: %d не найден", e.ID)
}

type HistoryForecastIncorrectStep struct {
	Step         int
	ForecastStep int
}

func (e *HistoryForecastIncorrectStep) Error() string {
	return fmt.Sprintf("Интервал отображения прогноза не может быть меньше интервала построения прогноза. Интервал построения прогноза: %d, интервал отображения прогноза: %d", e.ForecastStep, e.Step)
}

type ForecastProjectAttributeNotFound struct {
	AttrName    string
	ProjectName string
}

func (e *ForecastProjectAttributeNotFound) Error() string {
	return fmt.Sprintf("На проекте %s не задан атрибут %s", e.ProjectName, e.AttrName)
}

type EmptyProjectParams struct {
	Project string
	Params  []string
}

type HistoryForecastProjectAttributeNotFound struct {
	AttrName string
}

func (e *HistoryForecastProjectAttributeNotFound) Error() string {
	return fmt.Sprintf("Нельзя использовать параметры проекта: не задано значение %s в атрибутах проекта. Заполните его в разделе", e.AttrName)
}

func (e *EmptyProjectParams) Error() string {
	return fmt.Sprintf("Для проекта %q не заданы параметры: %v", e.Project, strings.Join(e.Params, ", "))
}

type ForecastDataNotFound struct{}

func (f *ForecastDataNotFound) Error() string {
	return "Отсутствуют данные прогноза для построения потребности"
}

type EmployeeHaveNotMainScheme struct {
	Fio string
}

func (e *EmployeeHaveNotMainScheme) Error() string {
	return fmt.Sprintf("У сотрудника %q не задана главная схема", e.Fio)
}

type EmployeeHaveNotMainSchemeAnalog struct {
	Fio     string
	Project string
}

func (e *EmployeeHaveNotMainSchemeAnalog) Error() string {
	return fmt.Sprintf("У сотрудника %q не задан аналог главной смены для проекта %q не задана главная схема", e.Fio, e.Project)
}

type UploadedFileMissingDates struct {
	Date []time.Time
}

func (e *UploadedFileMissingDates) Error() string {
	var strDates = make([]string, len(e.Date))
	for ix, date := range e.Date {
		strDates[ix] = date.Format(time_utils.DateLayout)
	}
	return fmt.Sprintf("В загруженном файле нет сведений по датам: %v", strings.Join(strDates, ", "))
}
