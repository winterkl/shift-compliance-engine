package schedule_entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCompareWorkShifts(t *testing.T) {

	tests := []struct {
		name string
		ws1  ScheduleWorkShift
		ws2  ScheduleWorkShift
		want bool
	}{
		{
			name: "Identical shifts",
			ws1:  ScheduleWorkShift{Begin: 96, End: 191},
			ws2:  ScheduleWorkShift{Begin: 96, End: 191},
			want: true,
		},
		{
			name: "Zero shifts",
			ws1:  ScheduleWorkShift{Begin: 0, End: 0},
			ws2:  ScheduleWorkShift{Begin: 0, End: 0},
			want: true,
		},
		{
			name: "Different Begin",
			ws1:  ScheduleWorkShift{Begin: 96, End: 191},
			ws2:  ScheduleWorkShift{Begin: 100, End: 191},
			want: false,
		},
		{
			name: "Different End",
			ws1:  ScheduleWorkShift{Begin: 96, End: 191},
			ws2:  ScheduleWorkShift{Begin: 96, End: 200},
			want: false,
		},
		{
			name: "Both Begin and End differ",
			ws1:  ScheduleWorkShift{Begin: 96, End: 191},
			ws2:  ScheduleWorkShift{Begin: 120, End: 215},
			want: false,
		},
		{
			name: "Same Begin, End swapped",
			ws1:  ScheduleWorkShift{Begin: 96, End: 191},
			ws2:  ScheduleWorkShift{Begin: 191, End: 96},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, CompareWorkShifts(tt.ws1, tt.ws2))
		})
	}
}

func TestCompareDays(t *testing.T) {

	baseDate := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	nextDate := baseDate.AddDate(0, 0, 1)

	ws1 := ScheduleWorkShift{Begin: 96, End: 191}
	ws2 := ScheduleWorkShift{Begin: 120, End: 215}

	tests := []struct {
		name  string
		days1 []*ScheduleShiftDay
		days2 []*ScheduleShiftDay
		want  bool
	}{
		{
			name:  "Both Empty",
			days1: []*ScheduleShiftDay{},
			days2: []*ScheduleShiftDay{},
			want:  true,
		},
		{
			name: "Single Day & Same Day Type ID",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
			},
			want: true,
		},
		{
			name: "Different Day Type ID",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeDayOffID},
			},
			want: false,
		},
		{
			name: "Single Day & Same Day Type & Same Work Shifts",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws1}},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws1}},
			},
			want: true,
		},
		{
			name: "Different Work Shifts",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws1}},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws2}},
			},
			want: false,
		},
		{
			name: "Different Number of Work Shifts",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws1}},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{&ws1, &ws2}},
			},
			want: false,
		},
		{
			name: "Days1 Has Day Bot Present in Days2",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
				{Day: nextDate, DayTypeID: DayTypeWorkID},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
			},
			want: false,
		},
		{
			name: "Multiple Days - All match",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
				{Day: nextDate, DayTypeID: DayTypeDayOffID},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
				{Day: nextDate, DayTypeID: DayTypeDayOffID},
			},
			want: true,
		},
		{
			name: "Multiple Days: Day Type ID differs",
			days1: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
				{Day: nextDate, DayTypeID: DayTypeDayOffID},
			},
			days2: []*ScheduleShiftDay{
				{Day: baseDate, DayTypeID: DayTypeWorkID},
				{Day: nextDate, DayTypeID: DayTypeWorkID},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, CompareDays(tt.days1, tt.days2))
		})
	}
}

func TestSchedule_GetShiftRates(t *testing.T) {

	// Begin=96 End=191 → 96 слотов × 5 мин = 480 мин = 8 часов
	ws8h := func() *ScheduleWorkShift {
		return &ScheduleWorkShift{Begin: 96, End: 191}
	}

	makeSchedule := func(days ...*ScheduleShiftDay) *Schedule {
		return &Schedule{Shift: ScheduleShift{Days: days}}
	}

	t.Run("Empty Days", func(t *testing.T) {

		from := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2024, time.January, 30, 0, 0, 0, 0, time.UTC)

		rates := makeSchedule().GetShiftRates(from, to)
		assert.Empty(t, rates)
	})

	t.Run("Ignored Day Types", func(t *testing.T) {

		from := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2024, time.January, 30, 0, 0, 0, 0, time.UTC)

		dayDate := time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC)

		tests := []struct {
			name      string
			dayTypeID int
		}{
			{"UnknownDayTypeID", UnknownDayTypeID},
			{"HookyDayTypeID", HookyDayTypeID},
			{"SickDayTypeID", SickDayTypeID},
			{"VacationDayTypeID", VacationDayTypeID},
			{"OwnExpenseDayTypeID", OwnExpenseDayTypeID},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {

				day := &ScheduleShiftDay{
					Day:       dayDate,
					DayTypeID: tt.dayTypeID,
					WorkShifts: []*ScheduleWorkShift{
						ws8h(),
					},
				}

				rates := makeSchedule(day).GetShiftRates(from, to)
				assert.Emptyf(t, rates, "dayTypeID=%d должен быть пропущен", tt.dayTypeID)
			})
		}
	})

	t.Run("Day Outside Date Range Is Not Counted", func(t *testing.T) {

		from := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2024, time.January, 30, 0, 0, 0, 0, time.UTC)

		day := &ScheduleShiftDay{
			Day:        time.Date(2024, time.February, 5, 0, 0, 0, 0, time.UTC),
			DayTypeID:  DayTypeWorkID,
			WorkShifts: []*ScheduleWorkShift{ws8h()},
		}

		rates := makeSchedule(day).GetShiftRates(from, to)
		assert.Empty(t, rates)
	})

	t.Run("Day Include To Interval", func(t *testing.T) {

		from := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2024, time.January, 30, 0, 0, 0, 0, time.UTC)

		day := &ScheduleShiftDay{
			Day:        time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
			DayTypeID:  DayTypeWorkID,
			WorkShifts: []*ScheduleWorkShift{ws8h()},
		}

		want := map[time.Time]float64{
			time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC): 8,
		}

		rates := makeSchedule(day).GetShiftRates(from, to)

		assert.Equal(t, want, rates)
	})

	t.Run("Monthly Accumulation", func(t *testing.T) {

		from := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2024, time.March, 31, 0, 0, 0, 0, time.UTC)

		t.Run("Two Days In same Month Accumulate Into One Key", func(t *testing.T) {

			days := []*ScheduleShiftDay{
				{Day: time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC), DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{ws8h()}},
				{Day: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC), DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{ws8h()}},
			}

			rates := makeSchedule(days...).GetShiftRates(from, to)

			want := map[time.Time]float64{
				time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC): 8 + 8,
			}

			assert.Equal(t, want, rates)
		})

		t.Run("Days In Different Months Produce Separate Keys", func(t *testing.T) {

			days := []*ScheduleShiftDay{
				{Day: time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC), DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{ws8h()}},
				{Day: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC), DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{ws8h()}},
				{Day: time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC), DayTypeID: DayTypeWorkID, WorkShifts: []*ScheduleWorkShift{ws8h()}},
			}

			rates := makeSchedule(days...).GetShiftRates(from, to)

			want := map[time.Time]float64{
				time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC):  8 + 8,
				time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC): 8,
			}

			assert.Equal(t, want, rates)
		})
	})
}
