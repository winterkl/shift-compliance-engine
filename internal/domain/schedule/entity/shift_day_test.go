package schedule_entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestScheduleShiftDay_IsThePastDay(t *testing.T) {

	now := time.Now()

	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.Local)
	yesterday := today.AddDate(0, 0, -1)
	tomorrow := today.AddDate(0, 0, 1)

	tests := []struct {
		name string
		day  ScheduleShiftDay
		want bool
	}{
		{
			name: "yesterday is past day",
			day:  ScheduleShiftDay{Day: yesterday},
			want: true,
		},
		{
			name: "today is not past day",
			day:  ScheduleShiftDay{Day: today},
			want: false,
		},
		{
			name: "tomorrow is not past day",
			day:  ScheduleShiftDay{Day: tomorrow},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.day.IsThePastDay())
		})
	}
}
