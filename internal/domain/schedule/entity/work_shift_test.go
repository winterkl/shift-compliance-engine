package schedule_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
)

func TestScheduleWorkShift_IntervalToTitle(t *testing.T) {
	tests := []struct {
		name      string
		workShift *ScheduleWorkShift
		want      string
	}{
		{
			name: "#1",
			workShift: &ScheduleWorkShift{
				Begin: 0,
				End:   107,
			},
			want: "00:00 - 09:00",
		},
		{
			name: "#2",
			workShift: &ScheduleWorkShift{
				Begin: 96,
				End:   239,
			},
			want: "08:00 - 20:00",
		},
		{
			name: "#3",
			workShift: &ScheduleWorkShift{
				Begin: 120,
				End:   179,
			},

			want: "10:00 - 15:00",
		},
		{
			name: "#4",
			workShift: &ScheduleWorkShift{
				Begin: 276,
				End:   359,
			},
			want: "23:00 - 06:00",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.workShift.IntervalToTitle())
		})
	}
}

func TestScheduleWorkShift_FindEventsIntersect(t *testing.T) {

	tests := []struct {
		name string
		ws   *ScheduleWorkShift
		want *apperrors.WorkShiftEventsIntersect
	}{
		{
			name: "Без пересечений",
			ws: &ScheduleWorkShift{
				Events: []*ScheduleShiftDayEvent{
					{
						ID:    100,
						Begin: 10,
						End:   20,
						EventType: &ScheduleEventType{
							Name: TypeTraining,
						},
					},
					{
						ID:    200,
						Begin: 30,
						End:   40,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						ID:    300,
						Begin: 50,
						End:   60,
						EventType: &ScheduleEventType{
							Name: TypeCoaching,
						},
					},
				},
			},
			want: nil,
		},
		{
			name: "Наложение разные типов событий",
			ws: &ScheduleWorkShift{
				Events: []*ScheduleShiftDayEvent{
					{
						ID:    100,
						Begin: 10,
						End:   30,
						EventType: &ScheduleEventType{
							Name: TypeTraining,
						},
					},
					{
						ID:    200,
						Begin: 20,
						End:   40,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						ID:    300,
						Begin: 35,
						End:   50,
						EventType: &ScheduleEventType{
							Name: TypeCoaching,
						},
					},
				},
			},
			want: nil,
		},
		{
			name: "С пересечениями",
			ws: &ScheduleWorkShift{
				Events: []*ScheduleShiftDayEvent{
					{
						ID:    100,
						Begin: 10,
						End:   20,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						ID:    200,
						Begin: 20,
						End:   35,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						ID:    300,
						Begin: 15,
						End:   25,
						EventType: &ScheduleEventType{
							Name: TypeTraining,
						},
					},
				},
			},
			want: &apperrors.WorkShiftEventsIntersect{
				EventIDs: []int{100, 200},
			},
		},
		{
			name: "С пересечениями Begin = End (5 минут)",
			ws: &ScheduleWorkShift{
				Events: []*ScheduleShiftDayEvent{
					{
						ID:    100,
						Begin: 10,
						End:   10,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						ID:    200,
						Begin: 10,
						End:   10,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
				},
			},
			want: &apperrors.WorkShiftEventsIntersect{
				EventIDs: []int{100, 200},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.ws.FindEventsIntersect())
		})
	}
}

func TestScheduleWorkShift_CalcEventsDurationMin(t *testing.T) {

	tests := []struct {
		name string
		ws   *ScheduleWorkShift
		want map[string][]int
	}{
		{
			name: "#1",
			ws: &ScheduleWorkShift{
				Begin: 96,
				End:   239,
				Events: []*ScheduleShiftDayEvent{
					{
						Begin: 120,
						End:   121,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						Begin: 144,
						End:   149,
						EventType: &ScheduleEventType{
							Name: TypeCoaching,
						},
					},
					{
						Begin: 172,
						End:   173,
						EventType: &ScheduleEventType{
							Name: TypeTraining,
						},
					},
					{
						Begin: 196,
						End:   201,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
					{
						Begin: 234,
						End:   235,
						EventType: &ScheduleEventType{
							Name: TypePause,
						},
					},
				},
			},
			want: map[string][]int{
				TypeWorkTime: {120, 110, 110, 110, 160, 20},
				TypePause:    {10, 30, 10},
				TypeCoaching: {30},
				TypeTraining: {10},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ws.CalcEventsDurationMin()
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestScheduleWorkShift_GroupEventTypesByMinuteOfDay(t *testing.T) {

	workTimeEventType := &ScheduleEventType{
		Name: TypeWorkTime,
	}
	pauseEventType := &ScheduleEventType{
		Name: TypePause,
	}

	mpEventTypes := map[string]*ScheduleEventType{
		TypeWorkTime: workTimeEventType,
		TypePause:    pauseEventType,
	}

	tests := []struct {
		name string
		ws   *ScheduleWorkShift
		want map[int]*ScheduleEventType
	}{
		{
			name: "#1 Work Shift With Events",
			ws: &ScheduleWorkShift{
				Begin: 0,
				End:   6,
				Events: []*ScheduleShiftDayEvent{
					{
						Begin:     1,
						End:       2,
						EventType: pauseEventType,
					},
					{
						Begin:     4,
						End:       5,
						EventType: pauseEventType,
					},
				},
			},
			want: map[int]*ScheduleEventType{
				// 0
				1: workTimeEventType,
				2: workTimeEventType,
				3: workTimeEventType,
				4: workTimeEventType,
				5: workTimeEventType,
				// 1
				6:  pauseEventType,
				7:  pauseEventType,
				8:  pauseEventType,
				9:  pauseEventType,
				10: pauseEventType,
				// 2
				11: pauseEventType,
				12: pauseEventType,
				13: pauseEventType,
				14: pauseEventType,
				15: pauseEventType,
				// 3
				16: workTimeEventType,
				17: workTimeEventType,
				18: workTimeEventType,
				19: workTimeEventType,
				20: workTimeEventType,
				// 4
				21: pauseEventType,
				22: pauseEventType,
				23: pauseEventType,
				24: pauseEventType,
				25: pauseEventType,
				// 5
				26: pauseEventType,
				27: pauseEventType,
				28: pauseEventType,
				29: pauseEventType,
				30: pauseEventType,
				// 6
				31: workTimeEventType,
				32: workTimeEventType,
				33: workTimeEventType,
				34: workTimeEventType,
				35: workTimeEventType,
			},
		},
		{
			name: "#2 Work Shift Without Events",
			ws: &ScheduleWorkShift{
				Begin: 0,
				End:   2,
			},
			want: map[int]*ScheduleEventType{
				// 0
				1: workTimeEventType,
				2: workTimeEventType,
				3: workTimeEventType,
				4: workTimeEventType,
				5: workTimeEventType,
				// 1
				6:  workTimeEventType,
				7:  workTimeEventType,
				8:  workTimeEventType,
				9:  workTimeEventType,
				10: workTimeEventType,
				// 2
				11: workTimeEventType,
				12: workTimeEventType,
				13: workTimeEventType,
				14: workTimeEventType,
				15: workTimeEventType,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ws.GroupEventTypesByMinuteOfDay(mpEventTypes)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestScheduleWorkShift_GroupEventTypesRange(t *testing.T) {

	workTimeEventType := &ScheduleEventType{
		Name: TypeWorkTime,
	}
	pauseEventType := &ScheduleEventType{
		Name: TypePause,
	}

	mpEventTypes := map[string]*ScheduleEventType{
		TypeWorkTime: workTimeEventType,
		TypePause:    pauseEventType,
	}

	tests := []struct {
		name string
		ws   *ScheduleWorkShift
		want map[ScheduleEventType][][2]int
	}{
		{
			name: "#1",
			ws: &ScheduleWorkShift{
				Begin: 2,
				End:   10,
				Events: []*ScheduleShiftDayEvent{
					{
						Begin:     4,
						End:       5,
						EventType: pauseEventType,
					},
					{
						Begin:     7,
						End:       8,
						EventType: pauseEventType,
					},
				},
			},
			want: map[ScheduleEventType][][2]int{
				*workTimeEventType: {
					{11, 20},
					{31, 35},
					{46, 55},
				},
				*pauseEventType: {
					{21, 30},
					{36, 45},
				},
			},
		},
		{
			name: "#2",
			ws: &ScheduleWorkShift{
				Begin: 0,
				End:   5,
			},
			want: map[ScheduleEventType][][2]int{
				*workTimeEventType: {
					{1, 30},
				},
			},
		},
		{
			name: "#3 События идут подряд",
			ws: &ScheduleWorkShift{
				Begin: 2,
				End:   10,
				Events: []*ScheduleShiftDayEvent{
					{
						Begin:     4,
						End:       5,
						EventType: pauseEventType,
					},
					{
						Begin:     6,
						End:       7,
						EventType: pauseEventType,
					},
				},
			},
			want: map[ScheduleEventType][][2]int{
				*workTimeEventType: {
					{11, 20},
					{41, 55},
				},
				*pauseEventType: {
					{21, 30},
					{31, 40},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ws.GroupEventTypesRange(mpEventTypes)
			assert.Equal(t, tt.want, result)
		})
	}
}
