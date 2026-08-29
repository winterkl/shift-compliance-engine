package schedule_entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
)

var (
	d1 = time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	d2 = time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC)
	d3 = time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC)
	d4 = time.Date(2024, time.January, 4, 0, 0, 0, 0, time.UTC)
	d5 = time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC)
	d6 = time.Date(2024, time.January, 6, 0, 0, 0, 0, time.UTC)
	d7 = time.Date(2024, time.January, 7, 0, 0, 0, 0, time.UTC)
)

func TestScheduleShift_SplitByInterval(t *testing.T) {

	project := project_entity.Project{
		ID:    10,
		Title: "Проект №1",
	}
	employee := employee_entity.Employee{
		ID:    20,
		Login: "i.ivanov",
		Fio:   "Иванов Иван Иванович",
	}

	type args struct {
		begin time.Time
		end   time.Time
	}
	tests := []struct {
		name  string
		shift ScheduleShift
		args  args
		want  []ScheduleShift
	}{
		{
			name: "Интервал полностью охватывает смену = 1 интервал",
			shift: ScheduleShift{
				ID:         100,
				Project:    &project,
				ProjectID:  project.ID,
				Employee:   &employee,
				EmployeeID: employee.ID,
				BeginAt:    d1,
				EndAt:      d3,
				Days: []*ScheduleShiftDay{
					{ShiftID: 100, Day: d1},
					{ShiftID: 100, Day: d2},
					{ShiftID: 100, Day: d3},
				},
			},
			args: args{
				begin: d1,
				end:   d5,
			},
			want: []ScheduleShift{
				{
					ID:         0,
					Project:    &project,
					ProjectID:  project.ID,
					Employee:   &employee,
					EmployeeID: employee.ID,
					BeginAt:    d1,
					EndAt:      d3,
					Days: []*ScheduleShiftDay{
						{ShiftID: 0, Day: d1},
						{ShiftID: 0, Day: d2},
						{ShiftID: 0, Day: d3},
					},
				},
			},
		},
		{
			name: "Разбиение смены на две части",
			shift: ScheduleShift{
				ID:         100,
				Project:    &project,
				ProjectID:  project.ID,
				Employee:   &employee,
				EmployeeID: employee.ID,
				BeginAt:    d1,
				EndAt:      d4,
				Days: []*ScheduleShiftDay{
					{ShiftID: 100, Day: d1},
					{ShiftID: 100, Day: d2},
					{ShiftID: 100, Day: d3},
					{ShiftID: 100, Day: d4},
				},
			},
			args: args{
				begin: d3,
				end:   d5,
			},
			want: []ScheduleShift{
				{
					ID:         0,
					Project:    &project,
					ProjectID:  project.ID,
					Employee:   &employee,
					EmployeeID: employee.ID,
					BeginAt:    d1,
					EndAt:      d2,
					Days: []*ScheduleShiftDay{
						{ShiftID: 0, Day: d1},
						{ShiftID: 0, Day: d2},
					},
				},
				{
					ID:         0,
					Project:    &project,
					ProjectID:  project.ID,
					Employee:   &employee,
					EmployeeID: employee.ID,
					BeginAt:    d3,
					EndAt:      d4,
					Days: []*ScheduleShiftDay{
						{ShiftID: 0, Day: d3},
						{ShiftID: 0, Day: d4},
					},
				},
			},
		},
		{
			name: "Интервал содержит дни, которых нет в коллекции Days",
			shift: ScheduleShift{
				ID:         102,
				Project:    &project,
				ProjectID:  project.ID,
				Employee:   &employee,
				EmployeeID: employee.ID,
				BeginAt:    d1,
				EndAt:      d3,
				Days: []*ScheduleShiftDay{
					{ShiftID: 102, Day: d1},
					{ShiftID: 102, Day: d3},
				},
			},
			args: args{
				begin: d1,
				end:   d3,
			},
			want: []ScheduleShift{
				{
					ID:         0,
					Project:    &project,
					ProjectID:  project.ID,
					Employee:   &employee,
					EmployeeID: employee.ID,
					BeginAt:    d1,
					EndAt:      d3,
					Days: []*ScheduleShiftDay{
						{ShiftID: 0, Day: d1},
						{ShiftID: 0, Day: d3},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := tt.shift.SplitByInterval(tt.args.begin, tt.args.end)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestScheduleShift_GetLengthAndRangeTitle(t *testing.T) {

	tests := []struct {
		name      string
		beginAt   time.Time
		endAt     time.Time
		wantLen   int
		wantTitle string
	}{
		{
			name:      "Single day shift",
			beginAt:   d1,
			endAt:     d1,
			wantLen:   1,
			wantTitle: "01.01.24",
		},
		{
			name:      "Five days shift within same month",
			beginAt:   d1,
			endAt:     d5,
			wantLen:   5,
			wantTitle: "01.01.2024 - 05.01.2024",
		},
		{
			name:      "Transitioning between year & month",
			beginAt:   time.Date(2024, time.December, 20, 0, 0, 0, 0, time.UTC),
			endAt:     time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC),
			wantLen:   22,
			wantTitle: "20.12.2024 - 10.01.2025",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := ScheduleShift{
				BeginAt: tt.beginAt,
				EndAt:   tt.endAt,
			}

			length := s.GetLength()
			assert.Equal(t, tt.wantLen, length)

			rangeTitle := s.GetRangeTitle()
			assert.Equal(t, tt.wantTitle, rangeTitle)
		})
	}
}

func TestScheduleShift_TypePredicates(t *testing.T) {

	tests := []struct {
		name      string
		shiftType int
		checkFunc func(s ScheduleShift) bool
		want      bool
	}{
		{"IsPhantom on TYPE_PHANTOM", TYPE_PHANTOM, func(s ScheduleShift) bool { return s.IsPhantom() }, true},
		{"IsPhantom on TYPE_REAL", TYPE_REAL, func(s ScheduleShift) bool { return s.IsPhantom() }, false},
		{"IsReal on TYPE_REAL", TYPE_REAL, func(s ScheduleShift) bool { return s.IsReal() }, true},
		{"IsReal on TYPE_PLANNED", TYPE_PLANNED, func(s ScheduleShift) bool { return s.IsReal() }, false},
		{"IsPlanned on TYPE_PLANNED", TYPE_PLANNED, func(s ScheduleShift) bool { return s.IsPlanned() }, true},
		{"IsPlanned on TYPE_DESIRED", TYPE_DESIRED, func(s ScheduleShift) bool { return s.IsPlanned() }, false},
		{"IsDesired on TYPE_DESIRED", TYPE_DESIRED, func(s ScheduleShift) bool { return s.IsDesired() }, true},
		{"IsDesired on TYPE_CHANGE", TYPE_CHANGE, func(s ScheduleShift) bool { return s.IsDesired() }, false},
		{"IsChange on TYPE_CHANGE", TYPE_CHANGE, func(s ScheduleShift) bool { return s.IsChange() }, true},
		{"IsChange on TYPE_SIDE", TYPE_SIDE, func(s ScheduleShift) bool { return s.IsChange() }, false},
		{"IsSide on TYPE_SIDE", TYPE_SIDE, func(s ScheduleShift) bool { return s.IsSide() }, true},
		{"IsSide on TYPE_COPIES", TYPE_COPIES, func(s ScheduleShift) bool { return s.IsSide() }, false},
		{"IsPlannedSnapshot on TYPE_PLANNED_SHAPSHOT", TYPE_PLANNED_SHAPSHOT, func(s ScheduleShift) bool { return s.IsPlannedSnapshot() }, true},
		{"IsPlannedSnapshot on TYPE_REAL", TYPE_REAL, func(s ScheduleShift) bool { return s.IsPlannedSnapshot() }, false},
		{"IsCopies on TYPE_COPIES", TYPE_COPIES, func(s ScheduleShift) bool { return s.IsCopies() }, true},
		{"IsCopies on TYPE_PHANTOM", TYPE_PHANTOM, func(s ScheduleShift) bool { return s.IsCopies() }, false},
		{"IsExchange on TYPE_EXCHANGED_DESIRED", TYPE_EXCHANGED_DESIRED, func(s ScheduleShift) bool { return s.IsExchange() }, true},
		{"IsExchange on TYPE_DESIRED", TYPE_DESIRED, func(s ScheduleShift) bool { return s.IsExchange() }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := ScheduleShift{Type: tt.shiftType}
			assert.Equal(t, tt.want, tt.checkFunc(s))
		})
	}
}

func TestNewScheduleShiftByPeriod(t *testing.T) {

	tests := []struct {
		name    string
		beginAt time.Time
		endAt   time.Time
		want    ScheduleShift
	}{
		{
			name:    "Single day period",
			beginAt: d1,
			endAt:   d1,
			want: ScheduleShift{
				BeginAt: d1,
				EndAt:   d1,
				Days: []*ScheduleShiftDay{
					{Day: d1},
				},
			},
		},
		{
			name:    "Three days period",
			beginAt: d1,
			endAt:   d3,
			want: ScheduleShift{
				BeginAt: d1,
				EndAt:   d3,
				Days: []*ScheduleShiftDay{
					{Day: d1},
					{Day: d2},
					{Day: d3},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got := NewScheduleShiftByPeriod(tt.beginAt, tt.endAt)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewShift(t *testing.T) {

	got := NewShift(d1, d2)

	assert.NotEmpty(t, got.GetUuid())

	want := ScheduleShift{
		BeginAt: d1,
		EndAt:   d2,
		uuid:    got.uuid,
		dayTypes: map[string]ScheduleDayType{
			DayTypeWork: {
				ID:                1,
				Name:              new(DayTypeWork),
				IsMutable:         true,
				IsWork:            true,
				IsWorkShiftEnable: true,
			},
			DayTypeOff: {
				ID:        2,
				Name:      new(DayTypeOff),
				IsMutable: true,
			},
		},
	}

	assert.Equal(t, want, got)

	customTypes := []ScheduleDayType{
		{ID: 10, Name: new(DayTypeSick), Title: "Больничный"},
	}
	got.SetDayTypes(customTypes)

	want.dayTypes = map[string]ScheduleDayType{
		DayTypeSick: customTypes[0],
	}

	assert.Equal(t, want, got)
}

func TestNewScheduleShift_Constructors(t *testing.T) {

	employee := &employee_entity.Employee{
		ID:    10,
		Login: "i.ivanov",
		Fio:   "Иванов Иван Иванович",
	}
	project := &project_entity.Project{
		ID:    20,
		Title: "Проект №1",
	}

	days := []*ScheduleShiftDay{
		{ID: 1, Day: d1},
		{ID: 2, Day: d2},
		{ID: 3, Day: d3},
	}

	t.Run("NewScheduleShiftExchange", func(t *testing.T) {
		got := NewScheduleShiftExchange(d1, days, 30, project.ID, employee.ID)
		want := &ScheduleShift{
			BeginAt:         d1,
			EndAt:           d1,
			Type:            TYPE_EXCHANGED_DESIRED,
			ProjectSchemeID: 30,
			ProjectID:       project.ID,
			EmployeeID:      employee.ID,
			Days:            days,
		}
		assert.Equal(t, want, got)
	})
}

func TestScheduleShift_DaysManagement(t *testing.T) {

	t.Run("GetDates", func(t *testing.T) {

		tests := []struct {
			name  string
			shift ScheduleShift
			want  []time.Time
		}{
			{
				name: "Empty days returns empty slice",
				shift: ScheduleShift{
					Days: nil,
				},
				want: []time.Time{},
			},
			{
				name: "Multiple days returns all dates",
				shift: ScheduleShift{
					Days: []*ScheduleShiftDay{
						{Day: d1},
						{Day: d2},
						{Day: d3},
					},
				},
				want: []time.Time{d1, d2, d3},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, tt.shift.GetDates())
			})
		}
	})

	t.Run("RemoveDays", func(t *testing.T) {

		baseShift := ScheduleShift{
			Days: []*ScheduleShiftDay{
				{ID: 10, Day: d1},
				{ID: 20, Day: d2},
				{ID: 30, Day: d3},
				{ID: 40, Day: d4},
				{ID: 50, Day: d5},
			},
		}

		tests := []struct {
			name    string
			beginAt time.Time
			endAt   time.Time
			wantIDs []int
		}{
			{
				name:    "Range matches days in middle",
				beginAt: d2,
				endAt:   d4,
				wantIDs: []int{20, 30, 40},
			},
			{
				name:    "Single day match",
				beginAt: d1,
				endAt:   d1,
				wantIDs: []int{10},
			},
			{
				name:    "Range outside shift days",
				beginAt: time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC),
				endAt:   time.Date(2024, time.February, 5, 0, 0, 0, 0, time.UTC),
				wantIDs: nil,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {

				got := baseShift.RemoveDays(tt.beginAt, tt.endAt)
				assert.Equal(t, tt.wantIDs, got)
			})
		}
	})
}

func TestScheduleShift_CreateDaysByCycle(t *testing.T) {

	workType := ScheduleDayType{ID: DayTypeWorkID, Title: "Рабочий"}
	offType := ScheduleDayType{ID: DayTypeDayOffID, Title: "Выходной"}

	dayTypes := map[string]ScheduleDayType{
		DayTypeWork: workType,
		DayTypeOff:  offType,
	}

	ws8h := [][]int{{96, 191}}

	makeWorkDay := func(date time.Time, shift *ScheduleShift, ws [][]int) *ScheduleShiftDay {
		day := NewScheduleShiftDay(date, workType.ID, ws)
		day.DayType = &workType
		day.Shift = shift
		return &day
	}

	makeOffDay := func(date time.Time, shift *ScheduleShift) *ScheduleShiftDay {
		day := NewScheduleShiftDay(date, offType.ID, nil)
		day.DayType = &offType
		day.Shift = shift
		return &day
	}

	tests := []struct {
		name     string
		beginAt  time.Time
		endAt    time.Time
		cycle    map[int][][]int
		makeWant func(s *ScheduleShift) ScheduleShift
	}{
		{
			name:    "Схема 2/2 (4 дня: 2 рабочих, 2 выходных)",
			beginAt: d1,
			endAt:   d4,
			cycle: map[int][][]int{
				0: ws8h,
				1: ws8h,
			},
			makeWant: func(s *ScheduleShift) ScheduleShift {
				return ScheduleShift{
					BeginAt: d1,
					EndAt:   d4,
					Days: []*ScheduleShiftDay{
						makeWorkDay(d1, s, ws8h),
						makeWorkDay(d2, s, ws8h),
						makeOffDay(d3, s),
						makeOffDay(d4, s),
					},
				}
			},
		},
		{
			name:    "Схема 5/2 (7 дней: 5 рабочих, 2 выходных)",
			beginAt: d1,
			endAt:   d5.AddDate(0, 0, 2),
			cycle: map[int][][]int{
				0: ws8h,
				1: ws8h,
				2: ws8h,
				3: ws8h,
				4: ws8h,
			},
			makeWant: func(s *ScheduleShift) ScheduleShift {
				return ScheduleShift{
					BeginAt: d1,
					EndAt:   d7,
					Days: []*ScheduleShiftDay{
						makeWorkDay(d1, s, ws8h),
						makeWorkDay(d2, s, ws8h),
						makeWorkDay(d3, s, ws8h),
						makeWorkDay(d4, s, ws8h),
						makeWorkDay(d5, s, ws8h),
						makeOffDay(d6, s),
						makeOffDay(d7, s),
					},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := ScheduleShift{BeginAt: tt.beginAt, EndAt: tt.endAt}
			s.CreateDaysByCycle(tt.cycle, tt.beginAt, dayTypes)

			want := tt.makeWant(&s)
			assert.Equal(t, want, s)
		})
	}
}

func TestScheduleShift_AddDay_CreateDay(t *testing.T) {

	dayType := &ScheduleDayType{
		ID:                DayTypeWorkID,
		IsWorkShiftEnable: true,
	}

	t.Run("CreateDay", func(t *testing.T) {

		s := ScheduleShift{BeginAt: d1}

		s.CreateDay(0, 96, 191, dayType)

		firstDay := &ScheduleShiftDay{
			Day:     d1,
			Shift:   &s,
			DayType: dayType,
			WorkShifts: []*ScheduleWorkShift{
				{Begin: 96, End: 191},
			},
		}
		firstDay.WorkShifts[0].Day = firstDay
		wantDays := []*ScheduleShiftDay{firstDay}

		assert.Equal(t, wantDays, s.Days)

		s.CreateDay(0, 100, 200, dayType)

		replaceFirstDay := &ScheduleShiftDay{
			Day:        d1,
			Shift:      &s,
			DayType:    dayType,
			WorkShifts: []*ScheduleWorkShift{{Begin: 100, End: 200}},
		}
		replaceFirstDay.WorkShifts[0].Day = replaceFirstDay
		wantDays = []*ScheduleShiftDay{replaceFirstDay}

		assert.Equal(t, wantDays, s.Days)

		s.CreateDay(1, 120, 215, dayType)

		secondDay := &ScheduleShiftDay{
			Day:        d2,
			Shift:      &s,
			DayType:    dayType,
			WorkShifts: []*ScheduleWorkShift{{Begin: 120, End: 215}},
		}
		secondDay.WorkShifts[0].Day = secondDay
		wantDays = []*ScheduleShiftDay{replaceFirstDay, secondDay}

		assert.Equal(t, wantDays, s.Days)

		s.CreateDay(2, 0, 0, dayType)

		thirdDay := &ScheduleShiftDay{
			Day:     d3,
			Shift:   &s,
			DayType: dayType,
		}
		wantDays = []*ScheduleShiftDay{replaceFirstDay, secondDay, thirdDay}

		assert.Equal(t, wantDays, s.Days)

	})

	t.Run("AddDay", func(t *testing.T) {

		tests := []struct {
			name      string
			shiftType int
			hasDay    bool
		}{
			{"Allowed TYPE_DESIRED", TYPE_DESIRED, true},
			{"Allowed TYPE_CHANGE", TYPE_CHANGE, true},
			{"Allowed TYPE_SIDE", TYPE_SIDE, true},
			{"Allowed TYPE_PLANNED_SHAPSHOT", TYPE_PLANNED_SHAPSHOT, true},
			{"Allowed TYPE_COPIES", TYPE_COPIES, true},
			{"Allowed TYPE_EXCHANGED_DESIRED", TYPE_EXCHANGED_DESIRED, true},
			{"Disallowed TYPE_REAL", TYPE_REAL, false},
			{"Disallowed TYPE_PLANNED", TYPE_PLANNED, false},
		}

		for _, tt := range tests {

			t.Run(tt.name, func(t *testing.T) {

				s := ScheduleShift{BeginAt: d1, Type: tt.shiftType}
				s.AddDay(0, 96, 191, dayType)

				assert.Equal(t, tt.hasDay, len(s.Days) > 0)
			})
		}
	})
}

func TestScheduleShift_Valid(t *testing.T) {

	tests := []struct {
		name        string
		days        []*ScheduleShiftDay
		expectedErr error
	}{
		{
			name:        "Valid: No days",
			days:        nil,
			expectedErr: nil,
		},
		{
			name: "Valid: Day without work shifts (выходной)",
			days: []*ScheduleShiftDay{
				{Day: d1},
			},
			expectedErr: nil,
		},
		{
			name: "Valid: Single 8-hour work shift (Begin 96, End 191)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 191},
					},
				},
			},
			expectedErr: nil,
		},
		{
			name: "Valid: Two non-overlapping work shifts in one day",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 143},
						{Begin: 156, End: 203},
					},
				},
			},
			expectedErr: nil,
		},
		{
			name: "Valid: Work shift with valid internal event",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{
							Begin: 96,
							End:   191,
							Events: []*ScheduleShiftDayEvent{
								{Begin: 120, End: 131},
							},
						},
					},
				},
			},
			expectedErr: nil,
		},
		{
			name: "Error: WorkShift duration less than MIN_DURATION (0.5h)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 98},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftMinDuration{MinDuration: MIN_DURATION},
		},
		{
			name: "Error: WorkShift duration greater than MAX_DURATION (17.5h)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 0, End: 215},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftMaxDuration{MaxDuration: MAX_DURATION},
		},
		{
			name: "Error: WorkShift Begin less than 0",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: -3, End: 95},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftBeginRange{Min: 0, Max: MaxPeriod},
		},
		{
			name: "Error: WorkShift Begin greater than MaxPeriod",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 576, End: 671},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftBeginRange{Min: 0, Max: MaxPeriod},
		},
		{
			name: "Error: WorkShift End greater than MaxPeriod",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 501, End: 596},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftEndRange{Min: 0, Max: MaxPeriod},
		},
		{
			name: "Error: WorkShift Begin not multiple of 3 (15 min)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 97, End: 191},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftBeginEndDiv{},
		},
		{
			name: "Error: Event outside work shift (before begin)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{
							Begin: 96,
							End:   191,
							Events: []*ScheduleShiftDayEvent{
								{Begin: 90, End: 120},
							},
						},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftEventOutside{},
		},
		{
			name: "Error: Event outside work shift (after end)",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{
							Begin: 96,
							End:   191,
							Events: []*ScheduleShiftDayEvent{
								{Begin: 180, End: 200},
							},
						},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftEventOutside{},
		},
		{
			name: "Error: Event with Begin < 0",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{
							Begin: 96,
							End:   191,
							Events: []*ScheduleShiftDayEvent{
								{Begin: -1, End: 120},
							},
						},
					},
				},
			},
			expectedErr: &apperrors.WorkShiftEventBeginRange{Min: 0, Max: MaxPeriod},
		},
		{
			name: "Error: Events intersect inside work shift",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{
							Begin: 96,
							End:   191,
							Events: []*ScheduleShiftDayEvent{
								{Begin: 120, End: 135},
								{Begin: 130, End: 145},
							},
						},
					},
				},
			},
			expectedErr: apperrors.WorkShiftEventsIntersect{},
		},
		{
			name: "Error: Day work shifts intersect",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 143},
						{Begin: 120, End: 167},
					},
				},
			},
			expectedErr: &apperrors.DayWorkShiftsIntersect{},
		},
		{
			name: "Error: First day is valid, second day has error",
			days: []*ScheduleShiftDay{
				{
					Day: d1,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 191},
					},
				},
				{
					Day: d2,
					WorkShifts: []*ScheduleWorkShift{
						{Begin: 96, End: 143},
						{Begin: 120, End: 167},
					},
				},
			},
			expectedErr: &apperrors.DayWorkShiftsIntersect{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := ScheduleShift{Days: tt.days}

			err := s.Valid()
			if tt.expectedErr != nil {
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestScheduleShift_Miscellaneous(t *testing.T) {

	s := ScheduleShift{
		BeginAt: d1,
		EndAt:   d2,
	}

	t.Run("GetBeginAt and GetEndAt", func(t *testing.T) {
		assert.Equal(t, d1, s.GetBeginAt())
		assert.Equal(t, d2, s.GetEndAt())
	})

	t.Run("SetIsPublish", func(t *testing.T) {

		s.SetIsPublish(true)
		assert.True(t, s.IsPublish)

		s.SetIsPublish(false)
		assert.False(t, s.IsPublish)
	})

	t.Run("GetUuid is idempotent and non-empty", func(t *testing.T) {

		u1 := s.GetUuid()
		assert.NotEmpty(t, u1)

		u2 := s.GetUuid()
		assert.Equal(t, u1, u2)
	})

	t.Run("IsMutable always returns true", func(t *testing.T) {
		assert.True(t, s.IsMutable())
	})

	t.Run("Hash is deterministic", func(t *testing.T) {

		h1 := s.Hash()
		h2 := s.Hash()

		assert.NotEmpty(t, h1)
		assert.Equal(t, h1, h2)

		sDifferent := ScheduleShift{BeginAt: d1, EndAt: d3}
		h3 := sDifferent.Hash()

		assert.NotEqual(t, h1, h3)
	})
}
