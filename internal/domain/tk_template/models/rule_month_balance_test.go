package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestMonthBalanceHelpers(t *testing.T) {
	bucket := &CalendarMonthBucket{
		Start: dateAt(2026, time.March, 1, 0),
		End:   dateAt(2026, time.March, 31, 0),
	}

	t.Run("is_full_month_true", func(t *testing.T) {
		req := NewCheckRequest(1, 1, false).WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0))
		assert.True(t, isFullMonthInRequest(req, bucket))
	})

	t.Run("is_full_month_false_partial", func(t *testing.T) {
		req := NewCheckRequest(1, 1, false).WithPeriod(dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 31, 0))
		assert.False(t, isFullMonthInRequest(req, bucket))
	})

	t.Run("is_full_month_false_empty_request", func(t *testing.T) {
		req := NewCheckRequest(1, 1, false)
		assert.False(t, isFullMonthInRequest(req, bucket))
		assert.False(t, isFullMonthInRequest(nil, bucket))
	})

	t.Run("day_start_day_end", func(t *testing.T) {
		day := time.Date(2026, time.March, 12, 15, 30, 40, 123, time.UTC)
		assert.Equal(t, time.Date(2026, time.March, 12, 0, 0, 0, 0, time.UTC), time_utils.DayStart(day))
		assert.Equal(t, time.Date(2026, time.March, 12, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC), time_utils.DayEnd(day))
	})
}
