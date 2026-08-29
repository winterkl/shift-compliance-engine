package schedule_entity

const (
	PauseEventTypeID           = 1
	CoachingEventTypeID        = 2
	TrainingEventTypeID        = 3
	MeetingTrainingEventTypeID = 4
	PrimaryTrainingEventTypeID = 5
	WorkTimeEventTypeID        = 6
	OfflineEventTypeID         = 7
	AwayEventTypeID            = 8
	DndEventTypeID             = 9
	AwayTechEventTypeID        = 11
	DinnerEventTypeID          = 13
)

const (
	TypeWorkTime = "WORKTIME"
	TypePause    = "PAUSE"
	TypeCoaching = "COACHING"
	TypeTraining = "TRAINING"
	TypeAwayTech = "AWAY_TECH"
	TypeDinner   = "DINNER"
	TypeOffline  = "OFFLINE"
)

var SelectEventTypes = map[string]string{
	TypeWorkTime: "Рабочее время",
	TypePause:    "Перерыв",
	TypeCoaching: "Коучинг",
	TypeTraining: "Тренинг/Брифинг",
	TypeAwayTech: "Тех.причина",
	TypeDinner:   "Обед",
	TypeOffline:  "Отключен",
}

type ScheduleEventType struct {
	ID                   int `bun:"id,pk,autoincrement"`
	Name                 string
	ExternalName         string `bun:",nullzero"`
	Title                string `title:"Название"`
	IsSystem             bool
	IsActive             bool `title:"Активность"`
	IsPAActive           bool
	IsScheduleCompliance bool
	Color                string
}

func NewScheduleEventType(title, name, color string, isActive, isPAActive bool) ScheduleEventType {
	et := ScheduleEventType{
		Name:       name,
		Title:      title,
		IsSystem:   false,
		IsActive:   isActive,
		IsPAActive: isPAActive,
		Color:      color,
	}

	return et
}

func (e *ScheduleEventType) Edit(title, color string, isActive, isPAActive, isScheduleCompliance bool) {

	e.Color = color
	e.IsActive = isActive
	e.IsPAActive = isPAActive

	// Обновление полей, если системный элемент
	if e.IsSystem {
		e.IsScheduleCompliance = isScheduleCompliance
	} else {
		e.Title = title
	}
}

func (e *ScheduleEventType) IsPause() bool {
	if e.ID != 0 {
		return e.ID == PauseEventTypeID
	}
	return e.Name == TypePause
}

func (e *ScheduleEventType) IsPAActiveEvent() bool {
	return e.IsPAActive
}

func (e *ScheduleEventType) GetName() string {
	return e.Name
}

func (e *ScheduleEventType) GetTitle() string {
	return e.Title
}

func (e *ScheduleEventType) GetID() int {
	return e.ID
}

func (e *ScheduleEventType) GetColor() string {
	return e.Color
}
