package schedule_entity

import (
	"encoding/binary"
	"fmt"
	"slices"
	"time"

	"github.com/cespare/xxhash/v2"
	"github.com/google/uuid"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ScheduleShiftType = int

const (
	TYPE_PHANTOM           ScheduleShiftType = 1
	TYPE_REAL              ScheduleShiftType = 2
	TYPE_PLANNED           ScheduleShiftType = 3
	TYPE_DESIRED           ScheduleShiftType = 4
	TYPE_CHANGE            ScheduleShiftType = 5
	TYPE_SIDE              ScheduleShiftType = 6
	TYPE_PLANNED_SHAPSHOT  ScheduleShiftType = 7
	TYPE_COPIES            ScheduleShiftType = 8
	TYPE_EXCHANGED_DESIRED ScheduleShiftType = 9
)

type ScheduleShift struct {
	ID              int `bun:"id,pk,autoincrement"`
	ProjectSchemeID int
	ProjectID       int
	Project         *project_entity.Project   `bun:"rel:belongs-to,join:project_id=id"`
	EmployeeID      int                       `bun:",nullzero"`
	Employee        *employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
	BeginAt         time.Time
	EndAt           time.Time
	Agent           string
	IsPublish       bool
	Type            int
	Days            []*ScheduleShiftDay `bun:"rel:has-many,join:id=shift_id"`
	uuid            string              `bun:"-"`
	dayTypes        map[string]ScheduleDayType
}

func (ss ScheduleShift) SplitByInterval(begin, end time.Time) []ScheduleShift {

	intervals := time_utils.SplitToIntervals(
		[2]time.Time{ss.BeginAt, ss.EndAt},
		[2]time.Time{begin, end},
	)

	mpDays := make(map[time.Time]ScheduleShiftDay)
	for _, day := range ss.Days {
		day.ShiftID = 0
		mpDays[day.Day] = *day
	}

	result := make([]ScheduleShift, len(intervals))
	for ix, interval := range intervals {
		result[ix] = ss
		result[ix].ID = 0
		result[ix].BeginAt = interval[0]
		result[ix].EndAt = interval[len(interval)-1]

		var scheduleDays []*ScheduleShiftDay
		for _, dayDt := range interval {
			if scheduleDay, ok := mpDays[dayDt]; ok {
				scheduleDays = append(scheduleDays, &scheduleDay)
			}
		}
		result[ix].Days = scheduleDays
	}

	return result
}

func NewScheduleShiftByPeriod(beginAt, endAt time.Time) ScheduleShift {
	scheduleShift := ScheduleShift{
		BeginAt: beginAt,
		EndAt:   endAt,
	}
	currentDay := beginAt
	for currentDay.Before(endAt) || currentDay.Equal(endAt) {
		day := ScheduleShiftDay{
			Day: currentDay,
		}
		scheduleShift.Days = append(scheduleShift.Days, &day)

		currentDay = currentDay.AddDate(0, 0, 1)
	}

	return scheduleShift
}

func NewScheduleShiftExchange(day time.Time, days []*ScheduleShiftDay, projectSchemeID, projectID, employeeID int) *ScheduleShift {
	scheduleShift := &ScheduleShift{
		BeginAt:         day,
		EndAt:           day,
		Type:            TYPE_EXCHANGED_DESIRED,
		ProjectSchemeID: projectSchemeID,
		ProjectID:       projectID,
		EmployeeID:      employeeID,
	}

	for key := range days {
		scheduleShift.Days = append(scheduleShift.Days, days[key])
	}

	return scheduleShift
}

func NewScheduleShiftSnapshot(beginAt, endAt time.Time, days []*ScheduleShiftDay) *ScheduleShift {
	if len(days) == 0 {
		return nil
	}

	scheduleShift := &ScheduleShift{
		BeginAt:         beginAt,
		EndAt:           endAt,
		Type:            TYPE_PLANNED_SHAPSHOT,
		EmployeeID:      days[0].Shift.EmployeeID,
		ProjectSchemeID: days[0].Shift.ProjectSchemeID,
		ProjectID:       days[0].Shift.ProjectID,
	}

	for _, day := range days {
		var workShifts [][]int
		for _, ws := range day.WorkShifts {
			workShifts = append(workShifts, []int{ws.Begin, ws.End})
		}
		ssDay := NewScheduleShiftDay(day.Day, day.DayType.ID, workShifts)
		scheduleShift.Days = append(scheduleShift.Days, &ssDay)
	}

	return scheduleShift
}

func NewScheduleShiftChanged(beginAt, endAt time.Time, employee *employee_entity.Employee, project *project_entity.Project, days []*ScheduleShiftDay) *ScheduleShift {
	scheduleShift := &ScheduleShift{
		BeginAt:    beginAt,
		EndAt:      endAt,
		Type:       TYPE_CHANGE,
		EmployeeID: employee.ID,
		Employee:   employee,
		ProjectID:  project.ID,
		Project:    project,
	}

	for key := range days {
		scheduleShift.Days = append(scheduleShift.Days, days[key])
	}

	return scheduleShift
}

func NewScheduleShiftSide(beginAt, endAt time.Time, employee *employee_entity.Employee, project *project_entity.Project, days []*ScheduleShiftDay) *ScheduleShift {
	scheduleShift := &ScheduleShift{
		BeginAt:    beginAt,
		EndAt:      endAt,
		Type:       TYPE_SIDE,
		EmployeeID: employee.ID,
		Employee:   employee,
		ProjectID:  project.ID,
		Project:    project,
	}

	for key := range days {
		scheduleShift.Days = append(scheduleShift.Days, days[key])
	}

	return scheduleShift
}

// Valid Валидация смены
func (ss *ScheduleShift) Valid() error {

	err := ss.validDays()
	if err != nil {
		return err
	}
	return nil
}

// ReplaceDays Замена дней смены
func (ss *ScheduleShift) ReplaceDays(days []*ScheduleShiftDay) {
	for _, newDay := range days {
		for ix, day := range ss.Days {
			if newDay.Day == day.Day {
				ss.Days[ix] = newDay
			}
		}
	}
}

func (ss *ScheduleShift) RemoveDays(beginAt, endAt time.Time) []int {
	var dayListID []int
	for _, day := range ss.Days {
		if (day.Day.After(beginAt) || day.Day.Equal(beginAt)) && (day.Day.Before(endAt) || day.Day.Equal(endAt)) {
			dayListID = append(dayListID, day.ID)
		}
	}
	return dayListID
}

// SetIsPublish Валидация смены
func (ss *ScheduleShift) SetIsPublish(publish bool) {
	ss.IsPublish = publish
}

// GetLength Получить длину смены в днях
func (ss *ScheduleShift) GetLength() int {
	return int(ss.EndAt.Sub(ss.BeginAt).Hours()/24) + 1
}

// GetRangeTitle Получить интервал действия смены в виде строки
func (ss *ScheduleShift) GetRangeTitle() string {
	if ss.BeginAt.Equal(ss.EndAt) {
		return ss.BeginAt.Format("02.01.06")
	}
	return fmt.Sprintf("%s - %s", ss.BeginAt.Format(time_utils.DateLayout), ss.EndAt.Format(time_utils.DateLayout))
}

// GetDates Получение всех дней смены в формате time.Time
func (ss *ScheduleShift) GetDates() []time.Time {
	var dates = make([]time.Time, len(ss.Days))

	for ix, day := range ss.Days {
		dates[ix] = day.Day
	}

	return dates
}

func (ss *ScheduleShift) IsPlanned() bool {
	return ss.Type == TYPE_PLANNED
}

func (ss *ScheduleShift) IsDesired() bool {
	return ss.Type == TYPE_DESIRED
}

func (ss *ScheduleShift) IsChange() bool {
	return ss.Type == TYPE_CHANGE
}

func (ss *ScheduleShift) IsCopies() bool {
	return ss.Type == TYPE_COPIES
}

func (ss *ScheduleShift) IsPlannedSnapshot() bool {
	return ss.Type == TYPE_PLANNED_SHAPSHOT
}

func (ss *ScheduleShift) IsSide() bool {
	return ss.Type == TYPE_SIDE
}

func (ss *ScheduleShift) IsPhantom() bool {
	return ss.Type == TYPE_PHANTOM
}

func (ss *ScheduleShift) IsReal() bool {
	return ss.Type == TYPE_REAL
}

func (ss *ScheduleShift) IsExchange() bool {
	return ss.Type == TYPE_EXCHANGED_DESIRED
}

// CreateDaysByCycle Создание дней смены из данных цикла
func (ss *ScheduleShift) CreateDaysByCycle(cycle map[int][][]int, beginAt time.Time, dayTypes map[string]ScheduleDayType) {
	dayTypeWork := dayTypes[DayTypeWork]
	dayTypeOff := dayTypes[DayTypeOff]

	for i := 0; i < ss.GetLength(); i++ {
		currentDay := beginAt.AddDate(0, 0, i)
		if _, ok := cycle[i]; ok {
			day := NewScheduleShiftDay(currentDay, dayTypeWork.ID, cycle[i])
			day.DayType = &dayTypeWork
			day.Shift = ss
			ss.Days = append(ss.Days, &day)
		} else {
			day := NewScheduleShiftDay(currentDay, dayTypeOff.ID, [][]int{})
			day.DayType = &dayTypeOff
			day.Shift = ss
			ss.Days = append(ss.Days, &day)
		}
	}
}

// validDays Валидация всех дней смены
func (ss *ScheduleShift) validDays() error {

	for _, day := range ss.Days {
		err := day.Valid()
		if err != nil {
			return err
		}
	}

	return nil
}

func (ss *ScheduleShift) AddDay(index, begin, end int, scheduleDayType *ScheduleDayType) *ScheduleShiftDay {

	if slices.Contains([]int{TYPE_DESIRED, TYPE_CHANGE, TYPE_SIDE, TYPE_PLANNED_SHAPSHOT, TYPE_COPIES, TYPE_EXCHANGED_DESIRED}, ss.Type) {
		return ss.CreateDay(index, begin, end, scheduleDayType)
	}

	return &ScheduleShiftDay{}
}

func (ss *ScheduleShift) CreateDay(index, begin, end int, scheduleDayType *ScheduleDayType) *ScheduleShiftDay {

	dayDate := ss.BeginAt
	dayDate = dayDate.AddDate(0, 0, index)
	day := ScheduleShiftDay{Day: dayDate, Shift: ss, DayType: scheduleDayType}

	if scheduleDayType != nil && scheduleDayType.IsWorkShiftEnable && end != 0 {
		day.AddWorkShift(begin, end)
	}

	if len(ss.Days) > index {
		ss.Days[index] = &day
		return ss.Days[index]
	}
	ss.Days = append(ss.Days, &day)

	return ss.Days[len(ss.Days)-1]
}

func NewShift(beginAt, endAt time.Time) ScheduleShift {
	shift := ScheduleShift{}
	shift.BeginAt = beginAt
	shift.EndAt = endAt
	shift.uuid = uuid.NewString()

	shift.dayTypes = map[string]ScheduleDayType{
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
	}

	return shift
}

func (ss *ScheduleShift) SetDayTypes(dayTypes []ScheduleDayType) {

	ss.dayTypes = make(map[string]ScheduleDayType)
	for _, dayType := range dayTypes {
		ss.dayTypes[dayType.GetName()] = dayType
	}
}

// GetBeginAt Получение начала смены
func (ss *ScheduleShift) GetBeginAt() time.Time {
	return ss.BeginAt
}

// GetEndAt Получение конца смены
func (ss *ScheduleShift) GetEndAt() time.Time {
	return ss.EndAt
}

// GetUuid Получение uuid
func (ss *ScheduleShift) GetUuid() string {

	if ss.uuid == "" {
		ss.uuid = uuid.NewString()
	}

	return ss.uuid
}

func (ss *ScheduleShift) Hash() string {
	h := xxhash.New()

	binary.Write(h, binary.LittleEndian, ss.BeginAt.Unix())
	binary.Write(h, binary.LittleEndian, ss.EndAt.Unix())

	binary.Write(h, binary.LittleEndian, int64(len(ss.Days)))

	for _, day := range ss.Days {
		hashStr := day.Hash()
		binary.Write(h, binary.LittleEndian, int64(len(hashStr)))
		h.Write([]byte(hashStr))
	}

	return fmt.Sprintf("%016x", h.Sum64())
}

func (ss *ScheduleShift) IsMutable() bool {
	return true
}
