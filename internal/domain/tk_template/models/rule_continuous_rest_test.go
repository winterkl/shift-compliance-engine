package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestMaxContinuousRest(t *testing.T) {
	t.Run("invalid_window", func(t *testing.T) {
		got := maxContinuousRest(dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 1, 0), nil)
		assert.Equal(t, time.Duration(0), got)
	})

	t.Run("no_shifts_full_window", func(t *testing.T) {
		start := dateAt(2026, time.March, 2, 0)
		end := dateAt(2026, time.March, 9, 0)
		got := maxContinuousRest(start, end, nil)
		assert.Equal(t, 7*24*time.Hour, got)
	})

	t.Run("clips_shifts_to_window", func(t *testing.T) {
		start := dateAt(2026, time.March, 2, 0)
		end := dateAt(2026, time.March, 9, 0)
		shifts := []*WorkShift{
			newShift(dateAt(2026, time.March, 1, 20), dateAt(2026, time.March, 2, 10), false),
			newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
			newShift(dateAt(2026, time.March, 5, 10), dateAt(2026, time.March, 9, 2), false),
		}

		got := maxContinuousRest(start, end, shifts)
		assert.Equal(t, 42*time.Hour, got)
	})
}

func TestContinuousRestRule_Check_AddsWeekViolationWhenNoneMeetsLimit(t *testing.T) {
	rule := NewContinuousRestRule()
	setting := &tk_template_entity.TKSetting{ContinuousRest: new(15)}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 4, 12), false),
		newShift(dateAt(2026, time.March, 4, 22), dateAt(2026, time.March, 6, 10), false),
		newShift(dateAt(2026, time.March, 6, 20), dateAt(2026, time.March, 8, 8), false),
		newShift(dateAt(2026, time.March, 8, 18), dateAt(2026, time.March, 9, 0), false),
	}
	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 9, 0), shifts, nil)

	violations, err := rule.Check(evalCtx)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), violations[0].Period.Begin)
	require.NotNil(t, violations[0].Period.End)
	assert.Equal(t, time_utils.EndOfWeek(dateAt(2026, time.March, 2, 0)), *violations[0].Period.End)
	assert.Equal(t, 15.0, violations[0].Norm)
	assert.Equal(t, 10.0, violations[0].Violation)
}

func TestContinuousRestRule_Check_SkipsWeekWhenAnyRestMeetsLimit(t *testing.T) {
	rule := NewContinuousRestRule()
	setting := &tk_template_entity.TKSetting{ContinuousRest: new(15)}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 4, 12), false),
		newShift(dateAt(2026, time.March, 5, 8), dateAt(2026, time.March, 6, 10), false), // 20h rest before this shift
		newShift(dateAt(2026, time.March, 6, 20), dateAt(2026, time.March, 8, 8), false),
		newShift(dateAt(2026, time.March, 8, 18), dateAt(2026, time.March, 9, 0), false),
	}
	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 9, 0), shifts, nil)

	violations, err := rule.Check(evalCtx)
	require.NoError(t, err)
	assert.Empty(t, violations)
}
