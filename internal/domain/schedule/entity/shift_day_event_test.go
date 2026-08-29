package schedule_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScheduleShiftDayEvent_GetLength(t *testing.T) {

	tests := []struct {
		name  string
		begin int
		end   int
		want  int
	}{
		{name: "One 5-min slot (begin==end)", begin: 10, end: 10, want: 1},
		{name: "Two slots", begin: 10, end: 11, want: 2},
		{name: "12 slots = 1 hour", begin: 0, end: 11, want: 12},
		{name: "Typical 8h shift: begin=96 end=191", begin: 96, end: 191, want: 96},
		{name: "Full day 288 slots", begin: 0, end: 287, want: 288},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ScheduleShiftDayEvent{Begin: tt.begin, End: tt.end}
			assert.Equal(t, tt.want, e.GetLength())
		})
	}
}

func TestScheduleShiftDayEvent_GetLengthInSeconds(t *testing.T) {

	tests := []struct {
		name    string
		begin   int
		end     int
		wantSec int
	}{
		{name: "1 slot = 300 seconds", begin: 0, end: 0, wantSec: 300},
		{name: "12 slots = 3600 seconds (1 hour)", begin: 0, end: 11, wantSec: 3600},
		{name: "96 slots = 28800 seconds (8 hours)", begin: 96, end: 191, wantSec: 28800},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ScheduleShiftDayEvent{Begin: tt.begin, End: tt.end}
			assert.Equal(t, tt.wantSec, e.GetLengthInSeconds())
		})
	}
}

func TestScheduleShiftDayEvent_GetLengthInMinutes(t *testing.T) {

	tests := []struct {
		name    string
		begin   int
		end     int
		wantMin int
	}{
		{name: "1 slot = 5 min", begin: 0, end: 0, wantMin: 5},
		{name: "12 slots = 60 min", begin: 0, end: 11, wantMin: 60},
		{name: "6 slots = 30 min", begin: 0, end: 5, wantMin: 30},
		{name: "96 slots = 480 min (8h)", begin: 0, end: 95, wantMin: 480},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ScheduleShiftDayEvent{Begin: tt.begin, End: tt.end}
			assert.Equal(t, tt.wantMin, e.GetLengthInMinutes())
		})
	}
}

func TestScheduleShiftDayEvent_GetLengthInHours(t *testing.T) {

	tests := []struct {
		name  string
		begin int
		end   int
		want  float64
	}{
		{name: "12 slots = 1.0 hour", begin: 0, end: 11, want: 1.0},
		{name: "6 slots = 0.5 hour", begin: 0, end: 5, want: 0.5},
		{name: "96 slots = 8.0 hours", begin: 0, end: 95, want: 8.0},
		{name: "3 slots = 0.25 hour", begin: 0, end: 2, want: 0.25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ScheduleShiftDayEvent{Begin: tt.begin, End: tt.end}
			assert.Equal(t, tt.want, e.GetLengthInHours())
		})
	}
}

func TestScheduleShiftDayEvent_Valid(t *testing.T) {

	tests := []struct {
		name    string
		begin   int
		end     int
		wantErr bool
	}{
		{
			name:  "Valid event begin=0 end=11",
			begin: 0, end: 11,
			wantErr: false,
		},
		{
			name:  "Valid end at MaxPeriod",
			begin: 0, end: MaxPeriod,
			wantErr: false,
		},
		{
			name:  "Valid single slot",
			begin: 100, end: 100,
			wantErr: false,
		},
		{
			name:  "Begin negative - error",
			begin: -1, end: 11,
			wantErr: true,
		},
		{
			name:  "Begin exceeds MaxPeriod - error",
			begin: MaxPeriod + 1, end: MaxPeriod + 2,
			wantErr: true,
		},
		{
			name:  "End negative - error",
			begin: 0, end: -1,
			wantErr: true,
		},
		{
			name:  "End exceeds MaxPeriod - error",
			begin: 0, end: MaxPeriod + 1,
			wantErr: true,
		},
		{
			name:  "End before begin - error",
			begin: 100, end: 50,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			e := &ScheduleShiftDayEvent{Begin: tt.begin, End: tt.end}
			err := e.Valid()

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

		})
	}
}

func TestScheduleShiftDayEvent_GetBeginGetEnd(t *testing.T) {

	var (
		begin = 42
		end   = 77
	)

	e := &ScheduleShiftDayEvent{
		Begin: begin,
		End:   end,
	}

	assert.Equal(t, begin, e.GetBegin())
	assert.Equal(t, end, e.GetEnd())
}

func TestScheduleShiftDayEvent_GetUuid(t *testing.T) {

	e1 := &ScheduleShiftDayEvent{}

	uuid1 := e1.GetUuid()
	assert.NotEmpty(t, uuid1)

	// Повторный вызов возвращает тот же uuid
	uuid2 := e1.GetUuid()
	assert.Equal(t, uuid1, uuid2)

	// Два разных объекта имеют разные uuid
	e2 := &ScheduleShiftDayEvent{}
	assert.NotEqual(t, uuid1, e2.GetUuid())
}
