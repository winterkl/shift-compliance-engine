package schedule_entity

import "slices"

const (
	DayTypeWork       = "WORK"
	DayTypeOff        = "DAYOFF"
	DayTypeSick       = "SICK"
	DayTypeHooky      = "HOOKY"
	DayTypeLost       = "LOST"
	DayTypeTransfer   = "TRANSLATED"
	DayTypeOwnExpense = "OWN_EXPENSE"
)

const (
	UnknownDayTypeID    = 0
	DayTypeWorkID       = 1
	DayTypeDayOffID     = 2
	HookyDayTypeID      = 6
	SickDayTypeID       = 4
	VacationDayTypeID   = 3
	SessionDayTypeID    = 5
	OwnExpenseDayTypeID = 8
	FiredDayTypeID      = 10
)

type ScheduleDayType struct {
	ID int `bun:"id,pk,autoincrement"`

	// TODO: Спилить Name, переведя все существующие зависимости на ID
	Name *string

	Title                string
	Color                string
	IsMutable            bool
	IsWork               bool
	IsWorkShiftEnable    bool
	IsActive             bool
	IsSystem             bool
	IsReport             bool
	IsScheduleCompliance bool
	IsFteCalc            bool
}

func NewScheduleDayType(title, color string, isActive, isReport, isWorkShiftEnable, isScheduleCompliance, isFteCalc bool) *ScheduleDayType {
	return &ScheduleDayType{
		Title:                title,
		Color:                color,
		IsMutable:            true,
		IsWork:               true,
		IsWorkShiftEnable:    isWorkShiftEnable,
		IsActive:             isActive,
		IsReport:             isReport,
		IsSystem:             false,
		IsScheduleCompliance: isScheduleCompliance,
		IsFteCalc:            isFteCalc,
	}
}

func (dayType *ScheduleDayType) Edit(title, color string, isActive, isReport, isWorkShiftEnable, isScheduleCompliance, isFteCalc bool) {

	dayType.Color = color
	dayType.IsReport = isReport

	dayType.Title = title
	dayType.IsActive = isActive

	dayType.IsScheduleCompliance = isScheduleCompliance
	dayType.IsWorkShiftEnable = isWorkShiftEnable
	dayType.IsFteCalc = isFteCalc

}

func (dayType *ScheduleDayType) IsWorkDay() bool {
	return dayType.GetName() == DayTypeWork || dayType.ID == DayTypeWorkID
}

func (dayType *ScheduleDayType) IsOffDay() bool {
	return dayType.GetName() == DayTypeOff
}

func (dayType *ScheduleDayType) IsSickDay() bool {
	return dayType.GetName() == DayTypeSick
}

func (dayType *ScheduleDayType) IsFiredDay() bool {
	return dayType.ID == FiredDayTypeID
}

func (dayType *ScheduleDayType) IsHookyDay() bool {
	return dayType.GetName() == DayTypeHooky || dayType.ID == HookyDayTypeID
}

func (dayType *ScheduleDayType) IsAbsenceOnlyFirstDay() bool {
	return slices.Contains([]string{DayTypeSick, DayTypeLost, DayTypeOwnExpense}, dayType.GetName())
}

func (dayType *ScheduleDayType) IsAbsenceDay() bool {
	return slices.Contains([]int{VacationDayTypeID, SessionDayTypeID}, dayType.ID)
}

func (dayType *ScheduleDayType) GetName() string {
	if dayType.Name == nil {
		return ""
	}
	return *dayType.Name
}

func (dayType *ScheduleDayType) GetTitle() string {
	return dayType.Title
}

func (dayType *ScheduleDayType) GetIsMutable() bool {
	return dayType.IsMutable
}

func (dayType *ScheduleDayType) GetIsWorkShiftEnable() bool {
	return dayType.IsWorkShiftEnable
}

func (dayType *ScheduleDayType) GetIsWork() bool {
	return dayType.IsWork
}
