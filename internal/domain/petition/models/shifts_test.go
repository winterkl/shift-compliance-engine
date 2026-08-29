package petition_models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

func TestGetDates(t *testing.T) {
	d1 := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2024, time.May, 2, 0, 0, 0, 0, time.UTC)

	days := []*DayItem{
		{Date: types.Date(d1)},
		{Date: types.Date(d2)},
	}

	got := GetDates(days)

	assert.Equal(t, []time.Time{d1, d2}, got)
	assert.Empty(t, GetDates(nil))
}

func TestDayItem_MapDay(t *testing.T) {
	testDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	// 08:00 -> To5 = 96
	timeStart := types.ShortTime(time.Date(1, 1, 1, 8, 0, 0, 0, time.UTC))
	// 09:00 -> To5 = 108. В MapDay end = 108 - 1 = 107
	timeEnd := types.ShortTime(time.Date(1, 1, 1, 9, 0, 0, 0, time.UTC))

	t.Run("Work day with valid shift maps work shifts", func(t *testing.T) {
		dayItem := &DayItem{
			Date:    types.Date(testDate),
			DayType: schedule_entity.DayTypeWorkID,
			Shifts: []*ShiftItem{
				{
					TimeStart: timeStart,
					TimeEnd:   timeEnd,
					Duration:  1.0,
				},
			},
		}

		result := dayItem.MapDay()

		assert.NotNil(t, result)
		assert.Equal(t, testDate, result.Day)
		assert.Equal(t, schedule_entity.DayTypeWorkID, result.DayTypeID)
		assert.Len(t, result.WorkShifts, 1)
		assert.Equal(t, 96, result.WorkShifts[0].Begin)
		assert.Equal(t, 107, result.WorkShifts[0].End)
	})

	t.Run("Work day with zero duration shift ignores that shift", func(t *testing.T) {
		dayItem := &DayItem{
			Date:    types.Date(testDate),
			DayType: schedule_entity.DayTypeWorkID,
			Shifts: []*ShiftItem{
				{
					TimeStart: timeStart,
					TimeEnd:   timeEnd,
					Duration:  0.0, // нулевая длительность
				},
			},
		}

		result := dayItem.MapDay()

		assert.NotNil(t, result)
		assert.Empty(t, result.WorkShifts)
	})

	t.Run("Non-work day (e.g. DayOff) does not map work shifts", func(t *testing.T) {
		dayItem := &DayItem{
			Date:    types.Date(testDate),
			DayType: schedule_entity.DayTypeDayOffID,
			Shifts: []*ShiftItem{
				{
					TimeStart: timeStart,
					TimeEnd:   timeEnd,
					Duration:  1.0,
				},
			},
		}

		result := dayItem.MapDay()

		assert.NotNil(t, result)
		assert.Equal(t, schedule_entity.DayTypeDayOffID, result.DayTypeID)
		assert.Empty(t, result.WorkShifts)
	})
}

func TestMapDays(t *testing.T) {
	testDate1 := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	testDate2 := time.Date(2024, time.May, 2, 0, 0, 0, 0, time.UTC)

	days := []*DayItem{
		{Date: types.Date(testDate1), DayType: schedule_entity.DayTypeWorkID},
		{Date: types.Date(testDate2), DayType: schedule_entity.DayTypeDayOffID},
	}

	result := MapDays(days)

	assert.Len(t, result, 2)
	assert.Equal(t, testDate1, result[0].Day)
	assert.Equal(t, schedule_entity.DayTypeWorkID, result[0].DayTypeID)
	assert.Equal(t, testDate2, result[1].Day)
	assert.Equal(t, schedule_entity.DayTypeDayOffID, result[1].DayTypeID)
}

func TestIntersectWorkShifts(t *testing.T) {
	testDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	otherDate := time.Date(2024, time.May, 2, 0, 0, 0, 0, time.UTC)

	// Реальная смена с 08:00 (96) до 10:00 (120)
	realDay := &schedule_entity.ScheduleShiftDay{
		Day: testDate,
	}
	realDay.AddWorkShift(96, 120)

	tests := []struct {
		name     string
		realDays []*schedule_entity.ScheduleShiftDay
		days     []*DayItem
		wantErr  error
	}{
		{
			name:     "Intersection found on the same date",
			realDays: []*schedule_entity.ScheduleShiftDay{realDay},
			days: []*DayItem{
				{
					Date: types.Date(testDate),
					Shifts: []*ShiftItem{
						{
							// 09:00 (108) до 11:00 (132) — пересекается с [96, 120]
							TimeStart: types.ShortTime(time.Date(1, 1, 1, 9, 0, 0, 0, time.UTC)),
							TimeEnd:   types.ShortTime(time.Date(1, 1, 1, 11, 0, 0, 0, time.UTC)),
						},
					},
				},
			},
			wantErr: &apperrors.PetitionScheduleIntersect{},
		},
		{
			name:     "No intersection on the same date",
			realDays: []*schedule_entity.ScheduleShiftDay{realDay},
			days: []*DayItem{
				{
					Date: types.Date(testDate),
					Shifts: []*ShiftItem{
						{
							// 12:00 (144) до 14:00 (168) — не пересекается с [96, 120]
							TimeStart: types.ShortTime(time.Date(1, 1, 1, 12, 0, 0, 0, time.UTC)),
							TimeEnd:   types.ShortTime(time.Date(1, 1, 1, 14, 0, 0, 0, time.UTC)),
						},
					},
				},
			},
			wantErr: nil,
		},
		{
			name:     "Matching time but different dates — no intersection",
			realDays: []*schedule_entity.ScheduleShiftDay{realDay},
			days: []*DayItem{
				{
					Date: types.Date(otherDate), // Другая дата
					Shifts: []*ShiftItem{
						{
							TimeStart: types.ShortTime(time.Date(1, 1, 1, 9, 0, 0, 0, time.UTC)),
							TimeEnd:   types.ShortTime(time.Date(1, 1, 1, 11, 0, 0, 0, time.UTC)),
						},
					},
				},
			},
			wantErr: nil,
		},
		{
			name:     "Empty days slices",
			realDays: nil,
			days:     nil,
			wantErr:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := IntersectWorkShifts(tt.realDays, tt.days)
			assert.Equal(t, tt.wantErr, err)
		})
	}
}
