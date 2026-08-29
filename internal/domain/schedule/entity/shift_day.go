package schedule_entity

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"github.com/cespare/xxhash/v2"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

const MaxWorkShiftCount = 2

type ScheduleShiftDay struct {
	ID         int `bun:"id,pk,autoincrement"`
	ShiftID    int
	Shift      *ScheduleShift `bun:"rel:belongs-to,join:shift_id=id"`
	Day        time.Time
	DayTypeID  int
	DayType    *ScheduleDayType     `bun:"rel:belongs-to,join:day_type_id=id"`
	WorkShifts []*ScheduleWorkShift `bun:"rel:has-many,join:id=day_id"`
}

func NewScheduleShiftDay(date time.Time, dayTypeID int, workShifts [][]int) ScheduleShiftDay {
	scheduleShiftDay := ScheduleShiftDay{
		Day:       date,
		DayTypeID: dayTypeID,
	}

	for _, ws := range workShifts {
		scheduleShiftDay.AddWorkShift(ws[0], ws[1])
	}

	return scheduleShiftDay
}

func (day *ScheduleShiftDay) IsThePastDay() bool {

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	dayDate := time.Date(day.Day.Year(), day.Day.Month(), day.Day.Day(), 0, 0, 0, 0, day.Day.Location())

	return dayDate.Before(today)
}

func (day *ScheduleShiftDay) IsFiredDay() bool {

	if day.DayTypeID != 0 {
		return day.DayTypeID == FiredDayTypeID
	}

	return day.DayType.IsFiredDay()
}

// GetDuration Продолжительность всех рабочих смен дня
func (day *ScheduleShiftDay) GetDuration() float64 {
	var duration float64
	for _, ws := range day.WorkShifts {
		duration += ws.GetDuration()
	}

	return duration
}

// GetDurationBeforeMidnight Продолжительность всех рабочих смен дня до полуночи
func (day *ScheduleShiftDay) GetDurationBeforeMidnight() float64 {
	var duration float64
	for _, ws := range day.WorkShifts {
		if ws.End > MaxDayPeriod {
			duration += ws.GetDurationBeforeMidnight()
		} else {
			duration += ws.GetDuration()
		}
	}

	return duration
}

// GetDurationAfterMidnight Продолжительность всех рабочих смен дня после полуночи
func (day *ScheduleShiftDay) GetDurationAfterMidnight() float64 {
	var duration float64
	for _, ws := range day.WorkShifts {
		if ws.End > MaxDayPeriod {
			duration += ws.GetDurationAfterMidnight()
		}
	}

	return duration
}

// GetTitle Заголовок для дня
func (day *ScheduleShiftDay) GetTitle() string {
	if !day.DayType.IsWorkDay() {
		if day.DayType.IsOffDay() {
			return "Вых."
		}

		return day.DayType.Title
	}

	if len(day.WorkShifts) == 0 {
		return "Вых."
	}

	var wsTitles []string

	for _, ws := range day.WorkShifts {
		wsTitles = append(wsTitles, ws.IntervalToTitle())
	}
	return strings.Join(wsTitles, ";")
}

// Valid Валидация дня
func (day *ScheduleShiftDay) Valid() error {

	err := day.validWorkShifts()
	if err != nil {
		return err
	}

	return nil
}

// IsEditable Проверка доступности редактирования дня
func (day *ScheduleShiftDay) IsEditable() bool {
	current := time_utils.NowTimeUTC()
	return day.Day.After(current)
}

// IsIntersectWorkShifts Проверить пересечение текущих рабочих смен с интервалом
func (day *ScheduleShiftDay) IsIntersectWorkShifts(begin, end int) bool {
	if begin > end {
		end += MaxDayPeriod + 1
	}

	for _, ws := range day.WorkShifts {
		if begin < ws.End && end > ws.Begin {
			return true
		}
	}

	return false
}

// GetLength Получит длину дня в 5-ти минутках
func (day *ScheduleShiftDay) GetLength() int {
	var length int
	for _, ws := range day.WorkShifts {
		length += ws.GetLength()
	}

	return length
}

// GetDay Получит день time.Time
func (day *ScheduleShiftDay) GetDay() time.Time {
	return day.Day
}

// GetWorkShiftIDs Получить все id рабочих смен
func (day *ScheduleShiftDay) GetWorkShiftIDs() []int {
	ids := make([]int, len(day.WorkShifts))
	for key, ws := range day.WorkShifts {
		ids[key] = ws.ID
	}
	return ids
}

// AddWorkShift Добавить рабочую смену
func (day *ScheduleShiftDay) AddWorkShift(begin, end int) *ScheduleWorkShift {
	if begin > end {
		end += MaxDayPeriod + 1
	}

	ws := ScheduleWorkShift{
		Begin: begin,
		End:   end,
		DayID: day.ID,
		Day:   day,
	}
	day.WorkShifts = append(day.WorkShifts, &ws)

	return day.WorkShifts[len(day.WorkShifts)-1]
}

// MoveWorkShift Переместить рабочую смену
func (day *ScheduleShiftDay) MoveWorkShift(oldBegin, newBegin int) error {

	if oldBegin == newBegin {
		return nil
	}

	if newBegin < 0 || newBegin > MaxDayPeriod {
		return &apperrors.WorkShiftBeginRange{Min: 0, Max: MaxDayPeriod}
	}

	movedWorkShift, err := day.GetWorkShiftByBegin(oldBegin)
	if err != nil {
		return err
	}

	newEnd := movedWorkShift.GetLength() + newBegin - 1

	var movedKey int
	for key, ws := range day.WorkShifts {
		if ws.ID == movedWorkShift.ID {
			movedKey = key
			continue
		}

		if newBegin <= ws.End && newEnd >= ws.Begin {
			return &apperrors.DayWorkShiftsIntersect{}
		}
	}

	err = day.WorkShifts[movedKey].Move(newBegin)

	return err
}

// DeleteWorkShift Удалить рабочую смену
func (day *ScheduleShiftDay) DeleteWorkShift(id int) {
	index := -1

	for i, ws := range day.WorkShifts {
		if ws.ID == id {
			index = i
			break
		}
	}

	if index != -1 {
		day.WorkShifts = append(day.WorkShifts[:index], day.WorkShifts[index+1:]...)
	}
}

// GetWorkShift Получить рабочую смену
func (day *ScheduleShiftDay) GetWorkShift(id int) (ScheduleWorkShift, error) {
	for _, ws := range day.WorkShifts {
		if ws.ID == id {
			return *ws, nil
		}
	}
	return ScheduleWorkShift{}, &apperrors.WorkShiftNotFound{}
}

// GetWorkShiftByBegin Получить рабочую смену по началу смены
func (day *ScheduleShiftDay) GetWorkShiftByBegin(begin int) (ScheduleWorkShift, error) {
	for _, ws := range day.WorkShifts {
		if ws.Begin == begin {
			return *ws, nil
		}
	}
	return ScheduleWorkShift{}, &apperrors.WorkShiftNotFound{}
}

// ClearWorkShifts очистить рабочие смены
func (day *ScheduleShiftDay) ClearWorkShifts() {
	day.WorkShifts = nil
}

// Валидация всех рабочих смен дня
func (day *ScheduleShiftDay) validWorkShifts() error {

	for _, ws := range day.WorkShifts {
		err := ws.Valid()
		if err != nil {
			return err
		}
	}

	err := day.intersectWorkShifts()

	return err
}

// Проверка пересечения рабочих смен внутри дня
func (day *ScheduleShiftDay) intersectWorkShifts() error {

	for i := 0; i < len(day.WorkShifts); i++ {
		for j := i + 1; j < len(day.WorkShifts); j++ {
			// Проверка пересечения интервалов
			if (day.WorkShifts[i].Begin <= day.WorkShifts[j].End && day.WorkShifts[i].End >= day.WorkShifts[j].Begin) ||
				(day.WorkShifts[j].Begin <= day.WorkShifts[i].End && day.WorkShifts[j].End >= day.WorkShifts[i].Begin) {
				return &apperrors.DayWorkShiftsIntersect{}
			}
		}
	}
	return nil
}

// Hash Хэш дня
func (day *ScheduleShiftDay) Hash() string {
	h := xxhash.New()
	binary.Write(h, binary.LittleEndian, int64(len(day.WorkShifts)))

	for _, ws := range day.WorkShifts {
		hashStr := ws.Hash()
		binary.Write(h, binary.LittleEndian, int64(len(hashStr)))
		h.Write([]byte(hashStr))
	}

	return fmt.Sprintf("%016x", h.Sum64())
}

// AddWorkShiftWithRefactor добавление к текущему дню рабочей смены с изменением периодов эвентов
func (day *ScheduleShiftDay) AddWorkShiftWithRefactor(workShift ScheduleWorkShift) {
	workShift.Begin = 0
	workShift.End = workShift.End - MaxDayPeriod

	var events []*ScheduleShiftDayEvent

	for ix := range workShift.Events {
		if workShift.Events[ix].Begin > MaxDayPeriod || workShift.Events[ix].End > MaxDayPeriod {
			events = append(events, &ScheduleShiftDayEvent{
				ID:          workShift.Events[ix].ID,
				WorkShiftID: workShift.Events[ix].WorkShiftID,
				WorkShift:   &workShift,
				EventTypeID: workShift.Events[ix].EventTypeID,
				EventType:   workShift.Events[ix].EventType,
				Begin:       workShift.Events[ix].Begin - MaxDayPeriod - 1,
				End:         workShift.Events[ix].End - MaxDayPeriod,
			})
		}
	}

	workShift.Events = events

	day.WorkShifts = append(day.WorkShifts, &workShift)
}

func (day *ScheduleShiftDay) GetRangeTitle() string {
	dateStr := day.Day.Format(time_utils.DateLayout)

	if len(day.WorkShifts) > 0 {
		firstShift := day.WorkShifts[0]

		timeStart := firstShift.GetBeginAsDateTime().Format(time_utils.ShortTimeLayout)
		timeEnd := firstShift.GetEndAsDateTime().Format(time_utils.ShortTimeLayout)

		return fmt.Sprintf("%s\n %s-%s", dateStr, timeStart, timeEnd)
	}

	return dateStr
}

func (day *ScheduleShiftDay) CopyFrom(sourceDay *ScheduleShiftDay) {
	day.DayType = sourceDay.DayType
	day.DayTypeID = sourceDay.DayTypeID

	if len(sourceDay.WorkShifts) == 0 {
		day.ClearWorkShifts()
	} else {
		for key, ws := range sourceDay.WorkShifts {
			if key < len(day.WorkShifts) {
				day.WorkShifts[key].Begin = ws.Begin
				day.WorkShifts[key].End = ws.End
			} else {
				day.AddWorkShift(ws.Begin, ws.End)
			}
		}

		for key := range day.WorkShifts {
			if key >= len(sourceDay.WorkShifts) {
				day.WorkShifts = append(day.WorkShifts[:key], day.WorkShifts[key+1:]...)
			}
		}
	}
}

func (day *ScheduleShiftDay) Clone() *ScheduleShiftDay {
	clone := *day
	clone.Shift = day.Shift
	clone.WorkShifts = make([]*ScheduleWorkShift, 0, len(day.WorkShifts))

	for _, ws := range day.WorkShifts {
		wsClone := *ws
		wsClone.Day = &clone
		wsClone.Events = make([]*ScheduleShiftDayEvent, 0, len(ws.Events))
		for _, ev := range ws.Events {
			evClone := *ev
			evClone.WorkShift = &wsClone
			wsClone.Events = append(wsClone.Events, &evClone)
		}
		clone.WorkShifts = append(clone.WorkShifts, &wsClone)
	}
	return &clone
}
