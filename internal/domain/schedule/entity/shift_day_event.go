package schedule_entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
)

type ScheduleShiftDayEvent struct {
	ID          int `bun:"id,pk,autoincrement"`
	WorkShiftID int
	WorkShift   *ScheduleWorkShift `bun:"rel:belongs-to,join:work_shift_id=id"`
	EventTypeID int
	EventType   *ScheduleEventType `bun:"rel:belongs-to,join:event_type_id=id"`
	Begin       int
	End         int
	uuid        string `bun:"-"`
}

// Valid Валидация события смены
func (e *ScheduleShiftDayEvent) Valid() error {

	if e.Begin < 0 || e.Begin > MaxPeriod {
		return &apperrors.WorkShiftEventBeginRange{
			Min: 0,
			Max: MaxPeriod,
		}
	}
	if e.End < 0 || e.End > MaxPeriod {
		return &apperrors.WorkShiftEventEndRange{
			Min: 0,
			Max: MaxPeriod,
		}
	}
	if e.End < e.Begin {
		return &apperrors.WorkShiftEventBeginMoreEnd{}
	}

	return nil
}

// Move сдвиг события
func (e *ScheduleShiftDayEvent) Move(newBegin int, useRules bool) bool {

	if e.Begin == newBegin {
		return false
	}

	if useRules && e.EventType.IsPause() {
		if newBegin > e.Begin {
			maxBegin := e.WorkShift.GetMaxBegin(*e)
			if maxBegin < newBegin {
				newBegin = maxBegin
			}
		} else {
			minBegin := e.WorkShift.GetMinBegin(*e)
			if minBegin > newBegin {
				newBegin = minBegin
			}
		}
	}

	if e.Begin == newBegin {
		return false
	}

	newEnd := newBegin + e.GetLength() - 1

	e.Begin = newBegin
	e.End = newEnd

	return true
}

// GetLength Длина события в 5 минутках
func (e *ScheduleShiftDayEvent) GetLength() int {
	return e.End - e.Begin + 1
}

// GetBeginAsDateTime Начало события в формате времени
func (e *ScheduleShiftDayEvent) GetBeginAsDateTime() time.Time {
	year, month, day := e.WorkShift.Day.Day.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration(e.Begin*5) * time.Minute)
}
func (e *ScheduleShiftDayEvent) GetBeginAsDateTimeByDate(dayDate time.Time) time.Time {
	year, month, day := dayDate.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration(e.Begin*5) * time.Minute)
}

// GetEndAsDateTime Конец события в формате времени
func (e *ScheduleShiftDayEvent) GetEndAsDateTime() time.Time {
	year, month, day := e.WorkShift.Day.Day.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((e.End+1)*5) * time.Minute)
}
func (e *ScheduleShiftDayEvent) GetEndAsDateTimeByDate(dayDate time.Time) time.Time {
	year, month, day := dayDate.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((e.End+1)*5) * time.Minute)
}

// GetLengthInSeconds Продолжительность события в секундах
func (e *ScheduleShiftDayEvent) GetLengthInSeconds() int {
	return e.GetLength() * 300
}

// GetLengthInMinutes Продолжительность события в минутах
func (e *ScheduleShiftDayEvent) GetLengthInMinutes() int {
	return e.GetLength() * 5
}

// GetLengthInHours Продолжительность события в часах
func (e *ScheduleShiftDayEvent) GetLengthInHours() float64 {
	return float64(e.GetLengthInMinutes()) / 60
}

// GetBegin Начало события в 5 минутках
func (e *ScheduleShiftDayEvent) GetBegin() int {
	return e.Begin
}

// GetEnd Конец события в 5 минутках
func (e *ScheduleShiftDayEvent) GetEnd() int {
	return e.End
}

// GetUuid Получить uuid события
func (e *ScheduleShiftDayEvent) GetUuid() string {

	if e.uuid == "" {
		e.uuid = uuid.NewString()
	}

	return e.uuid
}

// GetID Получить id события
func (e *ScheduleShiftDayEvent) GetID() int {
	return e.ID
}
