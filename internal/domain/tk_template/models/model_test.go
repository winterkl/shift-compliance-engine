package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestShiftHours(t *testing.T) {
	ws9 := newShift(dateAt(2026, time.March, 5, 7), dateAt(2026, time.March, 5, 16), false)
	assert.Equal(t, 9.0, ws9.shiftHours())

	ws0 := newShift(dateAt(2026, time.March, 5, 16), dateAt(2026, time.March, 5, 7), false)
	assert.Equal(t, 0.0, ws0.shiftHours())
}

func TestSumShiftHours(t *testing.T) {
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 5, 7), dateAt(2026, time.March, 5, 16), false),
		newShift(dateAt(2026, time.March, 6, 7), dateAt(2026, time.March, 6, 16), false),
	}
	assert.Equal(t, 18.0, sumShiftHours(shifts))
}

func TestShiftHoursInWindow(t *testing.T) {
	shift := newShift(dateAt(2026, time.March, 1, 22), dateAt(2026, time.March, 2, 8), false)
	assert.InDelta(t, 2.0, shift.shiftHoursInWindow(dateAt(2026, time.March, 1, 0), time_utils.EndOfWeek(dateAt(2026, time.March, 1, 0))), 0.000001)
	assert.InDelta(t, 8.0, shift.shiftHoursInWindow(time_utils.StartOfWeek(dateAt(2026, time.March, 2, 0)), time_utils.EndOfWeek(dateAt(2026, time.March, 2, 0))), 0.000001)
}

func TestSumShiftHoursInWindow(t *testing.T) {
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 1, 22), dateAt(2026, time.March, 2, 8), false),
		newShift(dateAt(2026, time.March, 2, 10), dateAt(2026, time.March, 2, 12), false),
	}
	assert.Equal(t, 10.0, sumShiftHoursInWindow(shifts, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 2, 23)))
}

func TestFilterShiftsByWindow(t *testing.T) {
	from := dateAt(2026, time.March, 2, 0)
	to := dateAt(2026, time.March, 2, 23)

	shiftBefore := newShift(dateAt(2026, time.March, 1, 8), dateAt(2026, time.March, 1, 16), false)
	shiftTouchStart := newShift(dateAt(2026, time.March, 1, 16), dateAt(2026, time.March, 2, 0), false)
	shiftIntersectLeft := newShift(dateAt(2026, time.March, 1, 20), dateAt(2026, time.March, 2, 2), false)
	shiftInside := newShift(dateAt(2026, time.March, 2, 8), dateAt(2026, time.March, 2, 16), false)
	shiftTouchEnd := newShift(dateAt(2026, time.March, 2, 23), dateAt(2026, time.March, 3, 5), false)
	shiftIntersectRight := newShift(dateAt(2026, time.March, 2, 22), dateAt(2026, time.March, 3, 2), false)
	shiftAfter := newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false)

	tests := []struct {
		name   string
		shifts []*WorkShift
		want   []*WorkShift
	}{
		{
			name: "returns_only_intersecting_shifts_in_source_order",
			shifts: []*WorkShift{
				shiftBefore,
				shiftTouchStart,
				shiftIntersectLeft,
				shiftInside,
				shiftTouchEnd,
				shiftIntersectRight,
				shiftAfter,
			},
			want: []*WorkShift{
				shiftTouchStart,
				shiftIntersectLeft,
				shiftInside,
				shiftTouchEnd,
				shiftIntersectRight,
			},
		},
		{
			name:   "empty_input",
			shifts: []*WorkShift{},
			want:   []*WorkShift{},
		},
		{
			name: "no_intersections",
			shifts: []*WorkShift{
				shiftBefore,
				shiftAfter,
			},
			want: []*WorkShift{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := filterShiftsByWindow(tt.shifts, from, to)
			assert.Equal(t, tt.want, filtered)
		})
	}
}

func TestBuildCalendarContext_UsesRequestPeriodAndSortsShifts(t *testing.T) {
	req := NewCheckRequest(1, 1, false).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0))
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 5, 8), dateAt(2026, time.March, 5, 16), false),
		newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
		newShift(dateAt(2026, time.March, 4, 8), dateAt(2026, time.March, 4, 16), false),
	}

	calendar := BuildCalendarContext(req, shifts)
	require.NotNil(t, calendar)

	assert.Equal(t, req.PeriodFrom, calendar.PeriodFrom)
	assert.Equal(t, req.PeriodTo, calendar.PeriodTo)
	assert.False(t, calendar.PeriodLessWeek)
	require.Len(t, calendar.SortedShifts, 3)
	assert.True(t, calendar.SortedShifts[0].BeginAt.Before(calendar.SortedShifts[1].BeginAt))
	assert.True(t, calendar.SortedShifts[1].BeginAt.Before(calendar.SortedShifts[2].BeginAt))
	assert.Len(t, calendar.WeekBuckets, 6)
	assert.Len(t, calendar.MonthBuckets, 1)
}

func TestResolvePeriod_FallbackFromShifts(t *testing.T) {
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 10, 7), dateAt(2026, time.March, 10, 16), false),
		newShift(dateAt(2026, time.March, 15, 8), dateAt(2026, time.March, 15, 17), false),
	}

	from, to := resolvePeriod(NewCheckRequest(1, 1, false), shifts)
	assert.Equal(t, shifts[0].BeginAt, from)
	assert.Equal(t, shifts[1].EndAt, to)
}

func TestResolvePeriod_FallbackUsesBeginWhenLastEndIsZero(t *testing.T) {
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 10, 7), dateAt(2026, time.March, 10, 16), false),
		{
			Day:     dateAt(2026, time.March, 15, 0),
			BeginAt: dateAt(2026, time.March, 15, 8),
			EndAt:   time.Time{},
		},
	}

	from, to := resolvePeriod(NewCheckRequest(1, 1, false), shifts)
	assert.Equal(t, shifts[0].BeginAt, from)
	assert.Equal(t, shifts[1].BeginAt, to)
}

func TestWeekAndMonthBoundaries(t *testing.T) {
	day := dateAt(2026, time.March, 1, 10) // Sunday
	weekStart := time_utils.StartOfWeek(day)
	weekEnd := time_utils.EndOfWeek(day)
	monthStart := time_utils.FirstDayOfMonth(day)
	monthEnd := time_utils.DayEnd(time_utils.LastDayOfMonth(day))
	assert.Equal(t, time.Monday, weekStart.Weekday())
	assert.Equal(t, dateAt(2026, time.February, 23, 0), weekStart)
	assert.Equal(t, weekStart.AddDate(0, 0, 7).Add(-time.Nanosecond), weekEnd)

	assert.Equal(t, dateAt(2026, time.March, 1, 0), monthStart)
	assert.Equal(t, dateAt(2026, time.April, 1, 0).Add(-time.Nanosecond), monthEnd)
}

func TestBuildWeekAndMonthBuckets_HoursAggregation(t *testing.T) {
	from := dateAt(2026, time.March, 1, 0)
	to := dateAt(2026, time.March, 31, 0)
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 8), dateAt(2026, time.March, 2, 16), false),
		newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
	}

	weeks := buildWeekBuckets(from, to, shifts)
	require.NotEmpty(t, weeks)
	assert.Equal(t, 16.0, weeks[1].TotalHours)

	months := buildMonthBuckets(from, to, shifts)
	require.Len(t, months, 1)
	assert.Equal(t, 16.0, months[0].TotalHours)
}

func TestBuildWeekBuckets_ClipsCrossingShiftByWeekWindow(t *testing.T) {
	from := dateAt(2026, time.March, 1, 0) // Sunday
	to := dateAt(2026, time.March, 8, 0)   // Sunday
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 1, 22), dateAt(2026, time.March, 2, 8), false), // 2h + 8h across weeks
	}

	weeks := buildWeekBuckets(from, to, shifts)
	require.Len(t, weeks, 2)
	assert.InDelta(t, 2.0, weeks[0].TotalHours, 0.000001)
	assert.InDelta(t, 8.0, weeks[1].TotalHours, 0.000001)
}

func TestMergeTargetShifts_ReplacesDayWithAllTargetShifts(t *testing.T) {
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 8), dateAt(2026, time.March, 2, 12), false),
		newShift(dateAt(2026, time.March, 2, 13), dateAt(2026, time.March, 2, 17), false),
		newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
	}

	targetShifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 7), dateAt(2026, time.March, 2, 11), true),
		newShift(dateAt(2026, time.March, 2, 12), dateAt(2026, time.March, 2, 18), true),
	}

	merged := mergeTargetShifts(shifts, targetShifts)
	require.Len(t, merged, 3)

	assert.Equal(t, targetShifts[0], merged[0])
	assert.Equal(t, targetShifts[1], merged[1])
	assert.Equal(t, shifts[2], merged[2])
}
