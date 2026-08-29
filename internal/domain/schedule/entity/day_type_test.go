package schedule_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScheduleDayType_GetName(t *testing.T) {
	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    string
	}{
		{
			name:    "Nil Name returns empty string",
			dayType: &ScheduleDayType{},
			want:    "",
		},
		{
			name: "Set Name returns its value",
			dayType: &ScheduleDayType{
				Name: new(DayTypeWork),
			},
			want: DayTypeWork,
		},
		{
			name: "Off day name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeOff),
			},
			want: DayTypeOff,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.GetName()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsWorkDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "By Name = WORK",
			dayType: &ScheduleDayType{
				ID:   0,
				Name: new(DayTypeWork),
			},
			want: true,
		},
		{
			name: "By ID = DayTypeWorkID",
			dayType: &ScheduleDayType{
				ID:   DayTypeWorkID,
				Name: nil,
			},
			want: true,
		},
		{
			name: "Off day name is not work",
			dayType: &ScheduleDayType{
				ID:   0,
				Name: new(DayTypeOff),
			},
			want: false,
		},
		{
			name:    "Nil name and wrong ID",
			dayType: &ScheduleDayType{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsWorkDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsOffDay(t *testing.T) {
	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "DAYOFF name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeOff),
			},
			want: true,
		},
		{
			name: "WORK name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeWork),
			},
			want: false,
		},
		{
			name:    "Nil name",
			dayType: &ScheduleDayType{},
			want:    false,
		},
		{
			name: "SICK name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeSick),
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsOffDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsSickDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "DAYOFF name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeOff),
			},
			want: false,
		},
		{
			name: "WORK name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeWork),
			},
			want: false,
		},
		{
			name:    "Nil name",
			dayType: &ScheduleDayType{},
			want:    false,
		},
		{
			name: "SICK name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeSick),
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsSickDay()
			assert.Equal(t, tt.want, got)
		})
	}

}

func TestScheduleDayType_IsFiredDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "Fired ID",
			dayType: &ScheduleDayType{
				ID: FiredDayTypeID,
			},
			want: true,
		},
		{
			name: "Work ID",
			dayType: &ScheduleDayType{
				ID: DayTypeWorkID,
			},
			want: false,
		},
		{
			name: "Unknown ID",
			dayType: &ScheduleDayType{
				ID: -120,
			},
			want: false,
		},
		{
			name: "Zero ID",
			dayType: &ScheduleDayType{
				ID: 0,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsFiredDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsHookyDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "HOOKY name",
			dayType: &ScheduleDayType{
				Name: new(DayTypeHooky),
			},
			want: true,
		},
		{
			name: "HookyDayTypeID",
			dayType: &ScheduleDayType{
				ID: HookyDayTypeID,
			},
			want: true,
		},
		{
			name: "Neither name nor ID",
			dayType: &ScheduleDayType{
				Name: new(DayTypeWork),
			},
			want: false,
		},
		{
			name:    "Nil name and wrong ID",
			dayType: &ScheduleDayType{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsHookyDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsAbsenceOnlyFirstDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "SICK is absence first day",
			dayType: &ScheduleDayType{
				Name: new(DayTypeSick),
			},
			want: true,
		},
		{
			name: "LOST is absence first day",
			dayType: &ScheduleDayType{
				Name: new(DayTypeLost),
			},
			want: true,
		},
		{
			name: "OWN_EXPENSE is absence first day",
			dayType: &ScheduleDayType{
				Name: new(DayTypeOwnExpense),
			},
			want: true,
		},
		{
			name: "WORK is not",
			dayType: &ScheduleDayType{
				Name: new(DayTypeWork),
			},
			want: false,
		},
		{
			name: "DAYOFF is not",
			dayType: &ScheduleDayType{
				Name: new(DayTypeOff),
			},
			want: false,
		},
		{
			name:    "Nil name is not",
			dayType: &ScheduleDayType{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsAbsenceOnlyFirstDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_IsAbsenceDay(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "vacation ID",
			dayType: &ScheduleDayType{
				ID: VacationDayTypeID,
			},
			want: true,
		},
		{
			name: "session ID",
			dayType: &ScheduleDayType{
				ID: SessionDayTypeID,
			},
			want: true,
		},
		{
			name: "work ID",
			dayType: &ScheduleDayType{
				ID: DayTypeWorkID,
			},
			want: false,
		},
		{
			name: "fired ID",
			dayType: &ScheduleDayType{
				ID: FiredDayTypeID,
			},
			want: false,
		},
		{
			name:    "zero ID",
			dayType: &ScheduleDayType{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.IsAbsenceDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_GetTitle(t *testing.T) {

	title := "Рабочий день"

	dt := &ScheduleDayType{
		Title: title,
	}

	assert.Equal(t, title, dt.GetTitle())
}

func TestScheduleDayType_GetIsMutable(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "Is mutable",
			dayType: &ScheduleDayType{
				IsMutable: true,
			},
			want: true,
		},
		{
			name: "Not mutable",
			dayType: &ScheduleDayType{
				IsMutable: false,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.GetIsMutable()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_GetIsWorkShiftEnable(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "Is Work Shift Enable",
			dayType: &ScheduleDayType{
				IsWorkShiftEnable: true,
			},
			want: true,
		},
		{
			name: "Not Work Shift Enable",
			dayType: &ScheduleDayType{
				IsWorkShiftEnable: false,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.GetIsWorkShiftEnable()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_GetIsWork(t *testing.T) {

	tests := []struct {
		name    string
		dayType *ScheduleDayType
		want    bool
	}{
		{
			name: "Is Work",
			dayType: &ScheduleDayType{
				IsWork: true,
			},
			want: true,
		},
		{
			name: "Not Work",
			dayType: &ScheduleDayType{
				IsWork: false,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dayType.GetIsWork()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleDayType_New_Edit(t *testing.T) {

	var (
		title                = "Тест"
		color                = "#FF0000"
		isActive             = true
		isReport             = false
		isWorkShiftEnable    = true
		isScheduleCompliance = true
		isFteCalc            = false
	)

	dt := NewScheduleDayType(
		title,
		color,
		isActive,
		isReport,
		isWorkShiftEnable,
		isScheduleCompliance,
		isFteCalc,
	)

	assert.Equal(t, title, dt.Title)
	assert.Equal(t, color, dt.Color)

	assert.Equal(t, isActive, dt.IsActive)
	assert.Equal(t, isReport, dt.IsReport)
	assert.Equal(t, isWorkShiftEnable, dt.IsWorkShiftEnable)
	assert.Equal(t, isScheduleCompliance, dt.IsScheduleCompliance)
	assert.Equal(t, isFteCalc, dt.IsFteCalc)

	var (
		editTitle                = "Новое"
		editColor                = "#EE0000"
		editIsActive             = false
		editIsReport             = true
		editIsWorkShiftEnable    = false
		editIsScheduleCompliance = false
		editIsFteCalc            = true
	)

	dt.Edit(
		editTitle,
		editColor,
		editIsActive,
		editIsReport,
		editIsWorkShiftEnable,
		editIsScheduleCompliance,
		editIsFteCalc,
	)

	assert.Equal(t, editTitle, dt.Title)
	assert.Equal(t, editColor, dt.Color)

	assert.Equal(t, editIsActive, dt.IsActive)
	assert.Equal(t, editIsReport, dt.IsReport)
	assert.Equal(t, editIsWorkShiftEnable, dt.IsWorkShiftEnable)
	assert.Equal(t, editIsScheduleCompliance, dt.IsScheduleCompliance)
	assert.Equal(t, editIsFteCalc, dt.IsFteCalc)
}
