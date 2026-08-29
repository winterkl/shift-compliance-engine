package schedule_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewScheduleEventType(t *testing.T) {

	tests := []struct {
		name       string
		title      string
		typeName   string
		color      string
		isActive   bool
		isPAActive bool
		want       ScheduleEventType
	}{
		{
			name:       "Filling all fields",
			title:      "Коучинг",
			typeName:   TypeCoaching,
			color:      "#0000FF",
			isActive:   true,
			isPAActive: true,
			want: ScheduleEventType{
				Title:      "Коучинг",
				Name:       TypeCoaching,
				Color:      "#0000FF",
				IsSystem:   false,
				IsActive:   true,
				IsPAActive: true,
			},
		},
		{
			name: "Empty fields",
			want: ScheduleEventType{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewScheduleEventType(tt.title, tt.typeName, tt.color, tt.isActive, tt.isPAActive)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestScheduleEventType_Edit(t *testing.T) {

	tests := []struct {
		name                  string
		initial               *ScheduleEventType
		editTitle             string
		editColor             string
		editIsActive          bool
		editIsPAActive        bool
		editIsSchedCompliance bool
		want                  *ScheduleEventType
	}{
		{
			name: "Update non-system (IsSchedCompliance Blocked)",
			initial: &ScheduleEventType{
				Title:                "Старое название",
				Color:                "#000000",
				IsSystem:             false,
				IsActive:             false,
				IsPAActive:           false,
				IsScheduleCompliance: false,
			},
			editTitle:             "Новое название",
			editColor:             "#FFFFFF",
			editIsActive:          true,
			editIsPAActive:        true,
			editIsSchedCompliance: true,
			want: &ScheduleEventType{
				Title:      "Новое название",
				Color:      "#FFFFFF",
				IsSystem:   false,
				IsActive:   true,
				IsPAActive: true,
				// Не обновляется для не-системных
				IsScheduleCompliance: false,
			},
		},
		{
			name: "Update system (Title Blocked)",
			initial: &ScheduleEventType{
				Title:    "Системное",
				Color:    "#000000",
				IsSystem: true,
			},
			editTitle:             "Попытка изменить (новое наименование)",
			editColor:             "#AAAAAA",
			editIsActive:          true,
			editIsPAActive:        true,
			editIsSchedCompliance: true,
			want: &ScheduleEventType{
				// Не обновляется у системных
				Title:      "Системное",
				Color:      "#AAAAAA",
				IsSystem:   true,
				IsActive:   true,
				IsPAActive: true,
				// Обновляется только у системных
				IsScheduleCompliance: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.initial.Edit(tt.editTitle, tt.editColor, tt.editIsActive, tt.editIsPAActive, tt.editIsSchedCompliance)
			assert.Equal(t, tt.want, tt.initial)
		})
	}
}

func TestScheduleEventType_IsPause(t *testing.T) {

	tests := []struct {
		name string
		et   ScheduleEventType
		want bool
	}{
		{
			name: "ID == PauseEventTypeID",
			et:   ScheduleEventType{ID: PauseEventTypeID},
			want: true,
		},
		{
			name: "Name == TypePause",
			et:   ScheduleEventType{Name: TypePause},
			want: true,
		},
		{
			name: "ID == CoachingEventTypeID",
			et:   ScheduleEventType{ID: CoachingEventTypeID},
			want: false,
		},
		{
			name: "Name == TypeWorkTime",
			et:   ScheduleEventType{Name: TypeWorkTime},
			want: false,
		},
		{
			name: "Empty struct → false",
			et:   ScheduleEventType{},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.et.IsPause())
		})
	}
}

func TestScheduleEventType_IsPAActiveEvent(t *testing.T) {

	tests := []struct {
		name       string
		isPAActive bool
		want       bool
	}{
		{"IsPAActive=true", true, true},
		{"IsPAActive=false", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			et := &ScheduleEventType{IsPAActive: tt.isPAActive}
			assert.Equal(t, tt.want, et.IsPAActiveEvent())
		})
	}
}

func TestScheduleEventType_GetName(t *testing.T) {

	tests := []struct {
		name     string
		typeName string
		want     string
	}{
		{"Work time name", TypeWorkTime, TypeWorkTime},
		{"Pause name", TypePause, TypePause},
		{"Empty name", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			et := &ScheduleEventType{Name: tt.typeName}
			assert.Equal(t, tt.want, et.GetName())
		})
	}
}

func TestScheduleEventType_GetTitle(t *testing.T) {

	const (
		workTimeTitle = "Рабочее время"
	)

	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"Returns title", workTimeTitle, workTimeTitle},
		{"Empty title", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			et := &ScheduleEventType{Title: tt.title}
			assert.Equal(t, tt.want, et.GetTitle())
		})
	}
}

func TestScheduleEventType_GetID(t *testing.T) {

	tests := []struct {
		name string
		id   int
		want int
	}{
		{"Pause ID", PauseEventTypeID, PauseEventTypeID},
		{"Work time ID", WorkTimeEventTypeID, WorkTimeEventTypeID},
		{"Zero ID", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			et := &ScheduleEventType{ID: tt.id}
			assert.Equal(t, tt.want, et.GetID())
		})
	}
}

func TestScheduleEventType_GetColor(t *testing.T) {

	const (
		color = "#FF0000"
	)

	tests := []struct {
		name  string
		color string
		want  string
	}{
		{"Hex color", color, color},
		{"Empty color", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			et := &ScheduleEventType{Color: tt.color}
			assert.Equal(t, tt.want, et.GetColor())
		})
	}
}

func TestSelectEventTypes_SelectEventTypes(t *testing.T) {

	tests := []struct {
		key  string
		want string
	}{
		{TypeWorkTime, "Рабочее время"},
		{TypePause, "Перерыв"},
		{TypeCoaching, "Коучинг"},
		{TypeTraining, "Тренинг/Брифинг"},
		{TypeAwayTech, "Тех.причина"},
		{TypeDinner, "Обед"},
		{TypeOffline, "Отключен"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := SelectEventTypes[tt.key]
			assert.Equal(t, tt.want, got)
		})
	}
}
