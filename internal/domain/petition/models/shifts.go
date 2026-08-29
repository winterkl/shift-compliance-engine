package petition_models

import (
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
)

type DayItem struct {
	ID      int
	Date    types.Date
	DayType int
	Shifts  []*ShiftItem
}

type ShiftItem struct {
	TimeStart types.ShortTime
	TimeEnd   types.ShortTime
	Duration  float64
}

func (di *DayItem) Validate(isRequiredErr apperrors.IsRequiredV2) {
	const (
		fieldID      = "id"
		fieldDate    = "date"
		fieldDayType = "day_type"
	)

	if di.ID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if time.Time(di.Date).IsZero() {
		isRequiredErr.AddField(fieldDate)
	}

	if di.DayType == 0 {
		isRequiredErr.AddField(fieldDayType)
	}
}

func (di *DayItem) MapDay() *schedule_entity.ScheduleShiftDay {
	var workShifts [][]int
	if di.DayType == schedule_entity.DayTypeWorkID {
		for _, ws := range di.Shifts {
			if ws.Duration != 0 {
				begin := period.To5(time.Time(ws.TimeStart))
				end := period.To5(time.Time(ws.TimeEnd)) - 1
				workShifts = append(workShifts, []int{begin, end})
			}
		}
	}
	return new(schedule_entity.NewScheduleShiftDay(time.Time(di.Date), di.DayType, workShifts))
}

func GetDates(days []*DayItem) []time.Time {
	dates := make([]time.Time, len(days))
	for ix := range days {
		dates[ix] = time.Time(days[ix].Date)
	}

	return dates
}

func MapDays(days []*DayItem) []*schedule_entity.ScheduleShiftDay {
	ssDays := make([]*schedule_entity.ScheduleShiftDay, len(days))
	for ix := range days {
		ssDays[ix] = days[ix].MapDay()
	}

	return ssDays
}

func IntersectWorkShifts(realDays []*schedule_entity.ScheduleShiftDay, days []*DayItem) error {
	for _, day := range days {
		for _, realDay := range realDays {
			if realDay.Day.Equal(time.Time(day.Date)) {
				for _, shift := range day.Shifts {
					begin := period.To5(time.Time(shift.TimeStart))
					end := period.To5(time.Time(shift.TimeEnd))
					if realDay.IsIntersectWorkShifts(begin, end) {
						return &apperrors.PetitionScheduleIntersect{}
					}
				}
			}
		}
	}
	return nil
}
