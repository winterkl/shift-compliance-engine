package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInterShiftRestRule_CheckShifts_TargetMode(t *testing.T) {
	rule := NewInterShiftRestRule()
	limit := 10 * time.Hour
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 1, 8), dateAt(2026, time.March, 1, 16), false),
		newShift(dateAt(2026, time.March, 1, 20), dateAt(2026, time.March, 1, 23), false),
		newShift(dateAt(2026, time.March, 2, 6), dateAt(2026, time.March, 2, 14), true),
	}

	violations, err := rule.checkShifts(limit, false, shifts, true)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, dateAt(2026, time.March, 1, 0), violations[0].Period.Begin)
	require.NotNil(t, violations[0].Period.End)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), *violations[0].Period.End)
	assert.Equal(t, 10.0, violations[0].Norm)
	assert.Equal(t, 7.0, violations[0].Violation)
}
