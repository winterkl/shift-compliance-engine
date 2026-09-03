package apperrors

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ProjectIncorrectType struct {
	Type string
}

func (e *ProjectIncorrectType) Error() string {
	return fmt.Sprintf("Некорректный тип проекта: %s:", e.Type)
}

type ProjectNotExist struct {
	ID int
}

func (e *ProjectNotExist) Error() string {
	return fmt.Sprintf("Проект с ID: %d не существует", e.ID)
}

type ProjectAttributeAlreadyExist struct {
	Attribute string
	BeginAt   time.Time
}

func (e *ProjectAttributeAlreadyExist) Error() string {
	return fmt.Sprintf("Значение атрибута %s на дату %s уже существует", e.Attribute, e.BeginAt.Format(time_utils.DateLayout))
}

type ProjectAttributeIncorrectType struct {
	Type string
}

func (e *ProjectAttributeIncorrectType) Error() string {
	return fmt.Sprintf("Некорректный тип атрибута: %s", e.Type)
}

type ProjectAttributePast struct {
	Message string
	BeginAt time.Time
}

func (e *ProjectAttributePast) Error() string {
	return fmt.Sprintf("Некорректная дата начала: %s. %s", e.BeginAt.Format(time_utils.DateLayout), e.Message)
}

type ProjectAttributeNotFound struct {
	ID int
}

func (e *ProjectAttributeNotFound) Error() string {
	return fmt.Sprintf("Атрибут  с ID: %d не найден", e.ID)
}

type ProjectUtlIncorrectLength struct {
}

func (e *ProjectUtlIncorrectLength) Error() string {
	return fmt.Sprintf("Некорректные данные кол-ва дней и часов, должно быть 7 дней и 24 часа")
}

type ProjectUtlAlreadyExist struct {
	BeginAt time.Time
}

func (e *ProjectUtlAlreadyExist) Error() string {
	return fmt.Sprintf("Значение utl на дату %s уже существует", e.BeginAt.Format(time_utils.DateLayout))
}

type ProjectUtlNotFound struct {
	ID int
}

func (e *ProjectUtlNotFound) Error() string {
	if e.ID != 0 {
		return fmt.Sprintf("UTL с ID: %d не найден", e.ID)
	}
	return "UTL не найден"
}

type ProjectAbsenteeismIncorrectLength struct {
}

func (e *ProjectAbsenteeismIncorrectLength) Error() string {
	return fmt.Sprintf("Некорректные данные кол-ва дней и часов, должно быть 7 дней и 24 часа")
}

type ProjectAbsenteeismAlreadyExist struct {
	BeginAt time.Time
}

func (e *ProjectAbsenteeismAlreadyExist) Error() string {
	return fmt.Sprintf("Значение absenteeism на дату %s уже существует", e.BeginAt.Format(time_utils.DateLayout))
}

type ProjectAbsenteeismNotFound struct {
	ID int
}

func (e *ProjectAbsenteeismNotFound) Error() string {
	if e.ID != 0 {
		return fmt.Sprintf("Absenteeism с ID: %d не найден", e.ID)
	}
	return "Absenteeism не найден"
}

type ProjectPauseRuleAlreadyExist struct {
	BeginAt time.Time
}

func (e *ProjectPauseRuleAlreadyExist) Error() string {
	return fmt.Sprintf("Перерывы на дату %s уже существуют", e.BeginAt.Format(time_utils.DateLayout))
}

type ProjectPauseRuleNotExist struct {
	ID int
}

func (e *ProjectPauseRuleNotExist) Error() string {
	return fmt.Sprintf("Правил перерывов с ID: %d не существует", e.ID)
}

type ProjectPauseRuleShiftAlreadyExist struct {
	Duration float64
}

func (e *ProjectPauseRuleShiftAlreadyExist) Error() string {
	return fmt.Sprintf("Перерыв для смены продолжительностью %.2f уже существует", e.Duration)
}

type ProjectPauseRuleNotFound struct {
	ID int
}

func (e *ProjectPauseRuleNotFound) Error() string {
	return fmt.Sprintf("Сетка перерывов  с ID: %d не найдена", e.ID)
}

type ProjectPauseRuleNotSet struct {
}

func (e *ProjectPauseRuleNotSet) Error() string {
	return "Не заданы правила перерывов"
}

type ProjectPauseRuleLenShifts struct {
	Durations []float64
}

func (e *ProjectPauseRuleLenShifts) Error() string {
	durations := strings.Trim(strings.Replace(fmt.Sprint(e.Durations), " ", ", ", -1), "[]")
	return fmt.Sprintf("Передано некорректное количество смен, необходимо указать перерывы для смен продолжительностью: %s", durations)
}

type EmployeeProjectSchemeAlreadyExist struct {
}

func (e *EmployeeProjectSchemeAlreadyExist) Error() string {
	return "Схема/смена проекта оператора с такими параметрами уже существует!"
}

type EmployeeProjectSchemeConstraint struct {
}

func (e *EmployeeProjectSchemeConstraint) Error() string {
	return "Схема/смена проекта не существует"
}

type EmployeeProjectSchemeNotFound struct {
	ID int
}

func (e *EmployeeProjectSchemeNotFound) Error() string {
	return fmt.Sprintf("Схема/смена проекта оператора c ID:%d не найдена", e.ID)
}

type EmployeeProjectSchemeIncorrectDates struct {
	DateStart time.Time
	DateEnd   time.Time
}

func (e *EmployeeProjectSchemeIncorrectDates) Error() string {
	return fmt.Sprintf("Дата начала %s периода не может быть больше даты окончания %s", e.DateStart.Format(time_utils.DateLayout), e.DateEnd.Format(time_utils.DateLayout))
}

type EpsLimitedPeriodDateEndNotSet struct{}

func (e *EpsLimitedPeriodDateEndNotSet) Error() string {
	return "Не задана дата окончания ограниченной схемы-смены оператора"
}

type ProjectEmptyList struct {
}

func (e *ProjectEmptyList) Error() string {
	return fmt.Sprintf("Список проектов пуст")
}

type ProjectNotFound struct {
	Title string
}

func (e *ProjectNotFound) Error() string {
	if e.Title != "" {
		return fmt.Sprintf("Проект %q не найден", e.Title)
	}
	return "Проект не найден"
}

type ProjectLinkAlreadyExist struct {
}

func (e *ProjectLinkAlreadyExist) Error() string {
	return "Связь уже существует"
}

type ProjectRestrictedAlreadyExist struct {
	BeginAt time.Time
	EndAt   *time.Time
}

func (e *ProjectRestrictedAlreadyExist) Error() string {
	date := e.BeginAt.Format("02.01.06")
	if e.EndAt != nil {
		if !e.EndAt.IsZero() {
			date = fmt.Sprintf("%v – %v", e.BeginAt.Format("02.01.06"), e.EndAt.Format("02.01.06"))
		}
	}
	return fmt.Sprintf("На проекте уже внесен запрет на %s. Измените даты или удалите конфликтующий период", date)
}

type ProjectRestrictedListAlreadyExist struct{}

func (e *ProjectRestrictedListAlreadyExist) Error() string {
	return "Обнаружены конфликтующие периоды. Скачайте файл с отчетом, внесите изменения в даты или удалите конфликтующие периоды"
}

type RestrictedTypeNotFound struct{}

func (e *RestrictedTypeNotFound) Error() string {
	return "Причины для отказа в обмене сменами не найден"
}

type RestrictedTypeAlreadyExist struct {
}

func (e *RestrictedTypeAlreadyExist) Error() string {
	return "Причина для отказа в обмене сменами уже существует"
}

type ProjectGroupAlreadyExist struct {
	Title string
}

func (e *ProjectGroupAlreadyExist) Error() string {
	return fmt.Sprintf("Группа проектов %q уже существует", e.Title)
}

type ProjectHasActiveOperators struct {
	Code           string `json:"code"`
	ProjectID      int    `json:"project_id,omitempty"`
	ProjectGroupID int    `json:"project_group_id,omitempty"`
}

func (e *ProjectHasActiveOperators) MarshalJSON() ([]byte, error) {

	const code = "ACTIVE_OPERATORS_DETECTED"

	type Alias ProjectHasActiveOperators

	return json.Marshal(&struct {
		Code string `json:"code"`
		*Alias
	}{
		Code:  code,
		Alias: (*Alias)(e),
	})
}

func (e *ProjectHasActiveOperators) Error() string {
	return fmt.Sprintf("Деактивация недоступна, имеются активные привязки оператор-проект")
}

type ProjectVacationRestrictedAlreadyExist struct {
	BeginAt time.Time
	EndAt   *time.Time
}

func (e *ProjectVacationRestrictedAlreadyExist) Error() string {
	date := e.BeginAt.Format("02.01.06")
	if e.EndAt != nil {
		if !e.EndAt.IsZero() {
			date = fmt.Sprintf("%v – %v", e.BeginAt.Format("02.01.06"), e.EndAt.Format("02.01.06"))
		}
	}
	return fmt.Sprintf("Невозможно добавить период. Он частично или полностью пересекается %v. "+
		"Измените даты или удалите конфликтующий период.", date)
}

type ProjectVacationSettingAlreadyExist struct {
	ApplicationAt time.Time
}

func (e *ProjectVacationSettingAlreadyExist) Error() string {
	return fmt.Sprintf("На проекте уже внесены настройки на %v", e.ApplicationAt.Format("02.01.06"))
}

type ProjectProductRateNotSet struct {
	ProjectID int `json:"project_id"`
	Year      int `json:"year"`
}

func (e *ProjectProductRateNotSet) MarshalJSON() ([]byte, error) {

	const code = "PRODUCT_RATE_NOT_SET"

	return json.Marshal(&struct {
		Code string `json:"code"`
	}{
		Code: code,
	})
}

func (e *ProjectProductRateNotSet) Error() string {
	return fmt.Sprintf("Производственная ставка по проекту ID=%d за %d год не задана", e.ProjectID, e.Year)
}
