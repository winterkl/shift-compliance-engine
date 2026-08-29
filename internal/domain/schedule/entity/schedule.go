package schedule_entity

import (
	"time"

	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type Schedule struct {
	Shift ScheduleShift
}

var mpShiftRateIgnoreDayType = map[int]struct{}{
	UnknownDayTypeID:    {},
	HookyDayTypeID:      {},
	SickDayTypeID:       {},
	VacationDayTypeID:   {},
	OwnExpenseDayTypeID: {},
}

func (schedule *Schedule) GetShiftRates(beginAt, endAt time.Time) map[time.Time]float64 {

	rates := make(map[time.Time]float64)
	for _, day := range schedule.Shift.Days {

		if _, ok := mpShiftRateIgnoreDayType[day.DayTypeID]; ok {
			continue
		}

		if time_utils.Between(beginAt, endAt, day.Day) {
			key := time.Date(day.Day.Year(), day.Day.Month(), 1, 0, 0, 0, 0, time.UTC)
			rates[key] += day.GetDuration()
		}
	}

	return rates
}

func SplitShifts(shifts map[int]ScheduleShift, dates []time.Time) []ScheduleShift {
	var shiftPeriods [][]time.Time

	for _, shift := range shifts {
		shiftPeriods = append(shiftPeriods, period.CreatePeriod(shift.BeginAt, shift.EndAt))
	}

	newPeriods := period.SplitPeriodsIntersect(shiftPeriods, dates)

	days := make(map[time.Time]*ScheduleShiftDay)
	shiftsBegin := make(map[time.Time]ScheduleShift, len(shifts))

	var sliceShifts []ScheduleShift
	for _, shift := range shifts {
		sliceShifts = append(sliceShifts, shift)
		shiftsBegin[shift.BeginAt] = shift
		for _, day := range shift.Days {
			days[day.Day] = day
		}
	}

	srcShift := shifts[0]
	var results []ScheduleShift

	for _, newPeriod := range newPeriods {
		begin := newPeriod[0]
		end := newPeriod[len(newPeriod)-1]

		var shift ScheduleShift
		if _, ok := shiftsBegin[begin]; ok {
			shift = shiftsBegin[begin]
			shift.EndAt = end
			srcShift = shift
		} else {
			shift = ScheduleShift{
				ProjectSchemeID: srcShift.ProjectSchemeID,
				ProjectID:       srcShift.ProjectID,
				Project:         srcShift.Project,
				EmployeeID:      srcShift.EmployeeID,
				Employee:        srcShift.Employee,
				BeginAt:         begin,
				EndAt:           end,
				IsPublish:       srcShift.IsPublish,
				Type:            srcShift.Type,
			}

		}

		var shDays []*ScheduleShiftDay
		for _, date := range newPeriod {
			day := days[date]
			day.Shift = &shift
			day.ShiftID = shift.ID
			shDays = append(shDays, day)
		}
		shift.Days = shDays

		results = append(results, shift)
	}

	return results

}

// CompareDays Сравнение дней смен
func CompareDays(days1, days2 []*ScheduleShiftDay) bool {

	// Проходим по всем дням, с которыми сравниваем
	for _, day := range days1 {

		equalDay := false

		for _, ssDay := range days2 {

			if ssDay.Day.Equal(day.Day) {

				if day.DayTypeID != ssDay.DayTypeID {
					return false
				}

				if len(day.WorkShifts) != len(ssDay.WorkShifts) {
					return false
				}
				for key, destWs := range ssDay.WorkShifts {
					if !CompareWorkShifts(*destWs, *day.WorkShifts[key]) {
						return false
					}
				}

				equalDay = true
			}
		}

		if !equalDay {
			return false
		}
	}

	return true
}

// CompareWorkShifts Сравнение рабочих смен
func CompareWorkShifts(ws1, ws2 ScheduleWorkShift) bool {
	if ws1.Begin != ws2.Begin || ws1.End != ws2.End {
		return false
	}

	return true
}
