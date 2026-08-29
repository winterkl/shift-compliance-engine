package models

import (
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

// ValidIntersect Проверка дней на пересечение смен
func ValidIntersect(days []schedule_entity.ScheduleShiftDay) error {
	var prevDay *schedule_entity.ScheduleShiftDay
	var currentBegin int
	var prevEnd int

	for key, day := range days {
		if prevDay == nil {
			prevDay = &days[key]
			continue
		}

		if len(prevDay.WorkShifts) > 0 {
			lastWorkShift := prevDay.WorkShifts[len(prevDay.WorkShifts)-1]
			prevEnd = lastWorkShift.End - schedule_entity.MaxDayPeriod - 1
		} else {
			prevEnd = -1
		}

		if len(day.WorkShifts) > 0 {
			currentBegin = day.WorkShifts[0].Begin
		} else {
			currentBegin = schedule_entity.MaxDayPeriod
		}

		if prevEnd >= currentBegin {
			return &apperrors.ScheduleShiftDayIntersect{}
		}

		prevDay = &days[key]

	}

	return nil
}
