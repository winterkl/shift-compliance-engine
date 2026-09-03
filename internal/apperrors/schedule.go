package apperrors

import (
	"fmt"
	"strings"
	"time"

	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type RealShiftNotFoundToCopy struct{}

func (e *RealShiftNotFoundToCopy) Error() string {
	return "Графики работы для копирования не найдены"
}

type ShiftPhantomAndCopiesOnlyDelete struct{}

func (e *ShiftPhantomAndCopiesOnlyDelete) Error() string {
	return "Можно удалять только фантомы и копии"
}

type ScheduleDayTypeCalcFteConstraint struct{}

func (e *ScheduleDayTypeCalcFteConstraint) Error() string {
	return fmt.Sprintf("Опция %q требует наличия опции %q", "Часы/FTE", "Сохранение смены внутри дня")
}

type ScheduleDayTypeNotFound struct {
	ID   int
	Name string
}

func (e *ScheduleDayTypeNotFound) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("Тип дня с именем: %s не найден", e.Name)
	}
	if e.ID != 0 {
		return fmt.Sprintf("Тип дня с ID: %d не найден", e.ID)
	}

	return "Тип дня не найден"
}

type ScheduleDayTypeAlreadyExists struct {
	Title string
	Color string
}

func (e *ScheduleDayTypeAlreadyExists) Error() string {
	return fmt.Sprintf("Тип дня с названием: %s или цветом: %s уже существует", e.Title, e.Color)
}

type ScheduleDayTypeDelete struct {
	Title string
}

func (e *ScheduleDayTypeDelete) Error() string {
	return fmt.Sprintf("Тип для с именем: %s -  системный, его нельзя удалить", e.Title)
}

type ScheduleDayTypeAlreadyOff struct {
	Day time.Time
}

func (e *ScheduleDayTypeAlreadyOff) Error() string {
	return fmt.Sprintf("День %s - является выходным", e.Day.Format(time_utils.DateLayout))
}

type ScheduleDayTypeAlreadyWork struct {
	Day time.Time
}

func (e *ScheduleDayTypeAlreadyWork) Error() string {
	return fmt.Sprintf("День %s - уже является рабочим", e.Day.Format(time_utils.DateLayout))
}

type ScheduleEventTypeNotFound struct {
	ID   int
	Name string
}

func (e *ScheduleEventTypeNotFound) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("Событие: %q не найдено", e.Name)
	}
	if e.ID != 0 {
		return fmt.Sprintf("Событие с ID: %d не найдено", e.ID)
	}
	return "Событие не найдено"
}

type ScheduleEventTypeAlreadyExists struct {
	Title string
}

func (e *ScheduleEventTypeAlreadyExists) Error() string {
	return fmt.Sprintf("Событие с именем: %s уже существует", e.Title)
}

type ScheduleEventTypeDelete struct {
	Title string
}

func (e *ScheduleEventTypeDelete) Error() string {
	return fmt.Sprintf("Событие с именем: %s - системное, его нельзя удалить", e.Title)
}

type ScheduleShiftDaysNotExist struct {
	Dates []time.Time
}

func (e *ScheduleShiftDaysNotExist) Error() string {
	var strDates = make([]string, len(e.Dates))
	for ix := range e.Dates {
		strDates[ix] = e.Dates[ix].Format(time_utils.DateLayout)
	}
	return fmt.Sprintf("Отсутствует плановый график на выбранные дни: %s", strings.Join(strDates, ","))
}

type ScheduleShiftDayNotExist struct {
}

func (e *ScheduleShiftDayNotExist) Error() string {
	return "Отсутствует плановый график на выбранный день"
}

type ProlongationEpsNotFound struct {
}

func (e *ProlongationEpsNotFound) Error() string {
	return "Не найдена схема/смена для продления"
}

type ProlongationDaysNotFound struct {
}

func (e *ProlongationDaysNotFound) Error() string {
	return "Нет подходящих дней для продления"
}

type DayWorkShiftsIntersect struct {
}

func (e *DayWorkShiftsIntersect) Error() string {
	return "Смены не могут пересекаться!"
}

type WorkShiftMinDuration struct {
	MinDuration float64
}

func (e *WorkShiftMinDuration) Error() string {
	return fmt.Sprintf("Продолжительность смены не может быть менее %.1f часа", e.MinDuration)
}

type WorkShiftMaxDuration struct {
	MaxDuration float64
}

func (e *WorkShiftMaxDuration) Error() string {
	return fmt.Sprintf("Продолжительность смены не может быть более %.1f часов", e.MaxDuration)
}

type WorkShiftBeginRange struct {
	Min int
	Max int
}

func (e *WorkShiftBeginRange) Error() string {
	return fmt.Sprintf("Начало смены должно лежать в интервале от %d до %d", e.Min, e.Max)
}

type WorkShiftEndRange struct {
	Min int
	Max int
}

func (e *WorkShiftEndRange) Error() string {
	return fmt.Sprintf("Конец смены должен лежать в интервале от %d до %d", e.Min, e.Max)
}

type WorkShiftBeginMoreEnd struct {
}

func (e *WorkShiftBeginMoreEnd) Error() string {
	return "Конец смены должен быть больше ее начала"
}

type WorkShiftBeginEndDiv struct {
}

func (e *WorkShiftBeginEndDiv) Error() string {
	return "Начало и конец смены должны быть кратны 15-ти минутам"
}

type WorkShiftEventBeginRange struct {
	Min int
	Max int
}

func (e *WorkShiftEventBeginRange) Error() string {
	return fmt.Sprintf("Начало события должно лежать в интервале от %d до %d", e.Min, e.Max)
}

type WorkShiftEventEndRange struct {
	Min int
	Max int
}

func (e *WorkShiftEventEndRange) Error() string {
	return fmt.Sprintf("Конец события должен лежать в интервале от %d до %d", e.Min, e.Max)
}

type WorkShiftEventBeginMoreEnd struct {
}

func (e *WorkShiftEventBeginMoreEnd) Error() string {
	return "Конец события должен быть больше его начала"
}

type WorkShiftEventsIntersect struct {
	EventIDs []int
}

func (e WorkShiftEventsIntersect) Error() string {
	return "События не могут пересекаться!"
}

type WorkShiftEventOutside struct {
}

func (e *WorkShiftEventOutside) Error() string {
	return "Событие не может быть вне рабочей смены!"
}

type SchemeNotSet struct {
}

func (e *SchemeNotSet) Error() string {
	return "Не задана схема-смена"
}

type ScheduleShiftDayNotFound struct {
	ID int
}

func (e *ScheduleShiftDayNotFound) Error() string {
	return fmt.Sprintf("День с ID: %d не найден", e.ID)
}

type ScheduleShiftDayIntersect struct {
}

func (e *ScheduleShiftDayIntersect) Error() string {
	return "Смена пересекается с существующей переходящей сменой"
}

type PauseEventBegin struct {
	MinBegin time.Time
}

func (e *PauseEventBegin) Error() string {
	return fmt.Sprintf("Первый перерыв должен быть не ранее %s", e.MinBegin.Format(time_utils.ShortTimeLayout))
}

type PauseEventEnd struct {
	MaxEnd time.Time
}

func (e *PauseEventEnd) Error() string {
	return fmt.Sprintf("Последний перерыв должен быть не позднее %s", e.MaxEnd.Format(time_utils.ShortTimeLayout))
}

type PauseEventCount struct {
	NeedCounts []int
}

func (e *PauseEventCount) Error() string {
	return ""
}

type PauseEventSum struct {
	NeedPause int
}

func (e *PauseEventSum) Error() string {
	return ""
}

type PauseEventIntervals struct {
}

func (e *PauseEventIntervals) Error() string {
	return fmt.Sprintf("Некорректная длина перерывов, корректная длина каждого перерыва задана в настройках проекта")
}

type PauseEventBetween struct {
	MinBetween time.Time
}

func (e *PauseEventBetween) Error() string {
	return fmt.Sprintf("Промежуток между перерывами слишком мал, минимальный интервал: %s", e.MinBetween.Format(time_utils.ShortTimeLayout))
}

type MaxWorkShift struct {
	Max int
}

func (e *MaxWorkShift) Error() string {
	return fmt.Sprintf("Не может более %d рабочих смен", e.Max)
}

type LastWorkShift struct {
}

func (e *LastWorkShift) Error() string {
	return fmt.Sprintf("Нельзя удалить последнюю смену")
}

type WorkShiftNotFound struct {
}

func (e *WorkShiftNotFound) Error() string {
	return fmt.Sprintf("Рабочая смена  не найдена")
}

type IntervalDivRange struct {
}

func (e *IntervalDivRange) Error() string {
	return fmt.Sprintf("Границы интервала должны быть кратны 15 минутам")
}

type WorkShiftEventNotFound struct {
}

func (e *WorkShiftEventNotFound) Error() string {
	return fmt.Sprintf("Событие не найдено")
}

type NotShiftForPlanned struct {
}

func (e *NotShiftForPlanned) Error() string {
	return fmt.Sprintf("Нет смен для планирования")
}

type ScheduleNoticeNotFound struct {
	ID int
}

func (e *ScheduleNoticeNotFound) Error() string {
	return fmt.Sprintf("Уведомление с ID: %d не найдено", e.ID)
}

type SchedulePublishErrorResponse struct {
	Items []ItemSchedulePublishErrorResponse `json:"items"`
}

func (e *SchedulePublishErrorResponse) Error() string {
	return fmt.Sprintf("Не всем сотрудникам запланированы перерывы.")
}

type ItemSchedulePublishErrorResponse struct {
	EmployeeID int                        `json:"employee_id"`
	Data       []SchedulePublishErrorData `json:"data"`
}

type SchedulePublishErrorData struct {
	Date          types.Date `json:"date"`
	NeedPause     int        `json:"need_pause"`
	IsMiddleNight bool       `json:"is_middle_night"`
}

type SchedulePastDayModificationError struct {
	Day time.Time
}

func (e *SchedulePastDayModificationError) Error() string {
	return fmt.Sprintf(
		"Нельзя изменять смены и события прошедшего дня (%s)",
		e.Day.Format(time_utils.DateLayout),
	)
}

type DeleteOnlyFutureShift struct{}

func (e *DeleteOnlyFutureShift) Error() string {
	return fmt.Sprintf("Разрешено удаление только будущих смен")
}
