package schedule_entity

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/cespare/xxhash/v2"
	"github.com/samber/lo"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

const (
	MaxPeriod    = 575
	MaxDayPeriod = 287
	MIN_DURATION = 0.5
	MAX_DURATION = 17.5
)

type ScheduleWorkShift struct {
	ID     int `bun:"id,pk,autoincrement"`
	DayID  int
	Day    *ScheduleShiftDay `bun:"rel:belongs-to,join:day_id=id"`
	Begin  int
	End    int
	Events []*ScheduleShiftDayEvent `bun:"rel:has-many,join:id=work_shift_id"`
}

// CalcEventsDurationMin Вычисляет количество и длительность событий в минутах
func (e *ScheduleWorkShift) CalcEventsDurationMin() map[string][]int {

	mpEventMinDurations := make(map[string][]int)

	for ix, event := range e.Events {

		// Левая граница интервала
		if ix == 0 && e.Begin != event.Begin {
			mpEventMinDurations[TypeWorkTime] = append(mpEventMinDurations[TypeWorkTime], (event.Begin-e.Begin)*5)
		}

		// Интервал события
		mpEventMinDurations[event.EventType.Name] = append(mpEventMinDurations[event.EventType.Name], (event.End-event.Begin+1)*5)

		// Если событием заканчивается смена
		if e.End == event.End {
			continue
		}

		// Правая граница интервала
		if ix == len(e.Events)-1 {
			mpEventMinDurations[TypeWorkTime] = append(mpEventMinDurations[TypeWorkTime], (e.End-event.End)*5)
		} else {
			// Серединный интервал
			mpEventMinDurations[TypeWorkTime] = append(mpEventMinDurations[TypeWorkTime], (e.Events[ix+1].Begin-1-event.End)*5)
		}
	}

	return mpEventMinDurations
}

// GroupEventTypesByMinuteOfDay Вычисляет количество и длительность событий в минутах
func (e *ScheduleWorkShift) GroupEventTypesByMinuteOfDay(mpEventTypes map[string]*ScheduleEventType) map[int]*ScheduleEventType {

	mpMinuteOfDayEventType := make(map[int]*ScheduleEventType, time_utils.MinutesInDay)

	// Если внутри смены нет событий
	if len(e.Events) == 0 {
		for ix := e.Begin; ix <= e.End; ix++ {
			for jx := 1; jx <= 5; jx++ {
				mpMinuteOfDayEventType[ix*5+jx] = mpEventTypes[TypeWorkTime]
			}
		}
	}

	for ix, event := range e.Events {

		// Левая граница интервала
		if ix == 0 && e.Begin != event.Begin {
			for jx := e.Begin; jx < event.Begin; jx++ {
				for kx := 1; kx <= 5; kx++ {
					mpMinuteOfDayEventType[jx*5+kx] = mpEventTypes[TypeWorkTime]
				}
			}
		}

		// Интервал события
		for jx := event.Begin; jx <= event.End; jx++ {
			for kx := 1; kx <= 5; kx++ {
				mpMinuteOfDayEventType[jx*5+kx] = mpEventTypes[event.EventType.Name]
			}
		}

		// Если событием заканчивается смена
		if e.End == event.End {
			continue
		}

		// Правая граница интервала
		if ix == len(e.Events)-1 {

			for jx := event.End + 1; jx <= e.End; jx++ {
				for kx := 1; kx <= 5; kx++ {
					mpMinuteOfDayEventType[jx*5+kx] = mpEventTypes[TypeWorkTime]
				}
			}

		} else {
			// Серединный интервал
			for jx := event.End + 1; jx <= e.Events[ix+1].Begin-1; jx++ {
				for kx := 1; kx <= 5; kx++ {
					mpMinuteOfDayEventType[jx*5+kx] = mpEventTypes[TypeWorkTime]
				}
			}

		}
	}

	return mpMinuteOfDayEventType
}

// GroupEventTypesRange ...
func (e *ScheduleWorkShift) GroupEventTypesRange(mpEventTypes map[string]*ScheduleEventType) map[ScheduleEventType][][2]int {

	mpMinuteOfDayEventType := make(map[ScheduleEventType][][2]int)

	workTimeEventType := mpEventTypes[TypeWorkTime]

	var begin, end int

	// Если только рабочее время без событий
	if len(e.Events) == 0 {
		mpMinuteOfDayEventType[*workTimeEventType] = append(mpMinuteOfDayEventType[*workTimeEventType], [2]int{e.Begin*5 + 1, (e.End + 1) * 5})
		return mpMinuteOfDayEventType
	}

	for ix, event := range e.Events {

		eventType := mpEventTypes[event.EventType.Name]

		// Левая граница интервала
		if ix == 0 && e.Begin != event.Begin {

			begin = e.Begin*5 + 1
			end = event.Begin * 5

			mpMinuteOfDayEventType[*workTimeEventType] = append(mpMinuteOfDayEventType[*workTimeEventType], [2]int{begin, end})

		}

		// Интервал события
		begin = event.Begin*5 + 1
		end = event.End*5 + 5
		mpMinuteOfDayEventType[*eventType] = append(mpMinuteOfDayEventType[*eventType], [2]int{begin, end})

		// Если событием заканчивается смена
		if e.End == event.End {
			continue
		}

		// Правая граница интервала
		if ix == len(e.Events)-1 {

			begin = (event.End+1)*5 + 1
			end = e.End*5 + 5

			mpMinuteOfDayEventType[*workTimeEventType] = append(mpMinuteOfDayEventType[*workTimeEventType], [2]int{begin, end})

		} else {

			// Если следующее событие начинается сразу после предыдущего
			if e.Events[ix].End+1 == e.Events[ix+1].Begin {
				continue
			}

			// Серединный интервал
			begin = (event.End+1)*5 + 1
			end = (e.Events[ix+1].Begin-1)*5 + 5

			mpMinuteOfDayEventType[*workTimeEventType] = append(mpMinuteOfDayEventType[*workTimeEventType], [2]int{begin, end})

		}
	}

	return mpMinuteOfDayEventType
}

// GetBeginAsDateTime Начало события в формате времени
func (e *ScheduleWorkShift) GetBeginAsDateTime() time.Time {

	var year, day int
	var month time.Month
	if e.Day != nil {
		year, month, day = e.Day.Day.Date()
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration(e.Begin*5) * time.Minute)
}
func (e *ScheduleWorkShift) GetBeginAsDateTimeByDate(dayDate time.Time) time.Time {
	year, month, day := dayDate.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration(e.Begin*5) * time.Minute)
}

// GetEndAsDateTime Конец события в формате времени
func (e *ScheduleWorkShift) GetEndAsDateTime() time.Time {
	var year, day int
	var month time.Month
	if e.Day != nil {
		year, month, day = e.Day.Day.Date()
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((e.End+1)*5) * time.Minute)
}
func (e *ScheduleWorkShift) GetEndAsDateTimeByDate(dayDate time.Time) time.Time {
	year, month, day := dayDate.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((e.End+1)*5) * time.Minute)
}

// GetEndBeforeMidnightAsDateTime Конец события до полуночи в формате времени
func (e *ScheduleWorkShift) GetEndBeforeMidnightAsDateTime() time.Time {
	var year, day int
	var month time.Month
	if e.Day != nil {
		year, month, day = e.Day.Day.Date()
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((MaxDayPeriod+1)*5) * time.Minute)
}

// GetBeginAfterMidnightAsDateTime Начало события после полуночи в формате времени
func (e *ScheduleWorkShift) GetBeginAfterMidnightAsDateTime() time.Time {

	var year, day int
	var month time.Month
	if e.Day != nil {
		year, month, day = e.Day.Day.Date()
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration(1*5) * time.Minute)
}

// GetEndAfterMidnightAsDateTime Конец события после полуночи в формате времени
func (e *ScheduleWorkShift) GetEndAfterMidnightAsDateTime() time.Time {
	var year, day int
	var month time.Month
	if e.Day != nil {
		year, month, day = e.Day.Day.Date()
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Add(time.Duration((e.End-MaxDayPeriod+1)*5) * time.Minute)
}

// GetDuration Получить продолжительность смены в часах
func (e *ScheduleWorkShift) GetDuration() float64 {
	return e.GetEndAsDateTime().Sub(e.GetBeginAsDateTime()).Hours()
}

// GetDurationBeforeMidnight Получить продолжительность смены до полуночи в часах
func (e *ScheduleWorkShift) GetDurationBeforeMidnight() float64 {
	return e.GetEndBeforeMidnightAsDateTime().Sub(e.GetBeginAsDateTime()).Hours()
}

// GetDurationAfterMidnight Получить продолжительность смены в часах
func (e *ScheduleWorkShift) GetDurationAfterMidnight() float64 {
	return e.GetEndAfterMidnightAsDateTime().Sub(e.GetBeginAfterMidnightAsDateTime()).Hours()
}

// GetRangeTitle Получить заголовок смены в формате чч:мм-чч:мм
func (e *ScheduleWorkShift) GetRangeTitle() string {
	return fmt.Sprintf("%s-%s", e.GetBeginAsDateTime().Format(time_utils.ShortTimeLayout), e.GetEndAsDateTime().Format(time_utils.ShortTimeLayout))
}

// GetRangeTitleWithHours Возвращает заголовок временного интервала рабочей смены с количеством часов
func (e *ScheduleWorkShift) GetRangeTitleWithHours() string {
	hourLength := e.GetEndAsDateTime().Sub(e.GetBeginAsDateTime()).Hours()
	rounded := math.Round(hourLength*10) / 10
	return fmt.Sprintf("%s-%s/%v", e.GetBeginAsDateTime().Format(time_utils.ShortTimeLayout), e.GetEndAsDateTime().Format(time_utils.ShortTimeLayout), rounded)
}

// GetTitle Получить заголовок смены в формате чч-?мм/чч-?мм
func (e *ScheduleWorkShift) GetTitle() string {
	title := fmt.Sprintf("%d", e.GetBeginAsDateTime().Hour())
	if minute := e.GetBeginAsDateTime().Minute(); minute > 0 {
		title += fmt.Sprintf("-%d", minute)
	}
	title += fmt.Sprintf("/%d", e.GetEndAsDateTime().Hour())
	if minute := e.GetEndAsDateTime().Minute(); minute > 0 {
		title += fmt.Sprintf("-%d", minute)
	}
	return title
}

// GetDurationTitle Получить заголовок продолжительности смены
func (e *ScheduleWorkShift) GetDurationTitle() string {
	duration := e.GetDuration()
	intPart, fracPart := math.Modf(duration)
	if fracPart == 0 {
		return fmt.Sprintf("%d", int(intPart))
	}
	return fmt.Sprintf("%.1f", duration)
}

// GetLength Длина смены в 5 минутках
func (e *ScheduleWorkShift) GetLength() int {
	return e.End - e.Begin + 1
}

// GetEventIDs Получить все id событий смены
func (e *ScheduleWorkShift) GetEventIDs() []int {
	ids := make([]int, len(e.Events))
	for key, event := range e.Events {
		ids[key] = event.ID
	}
	return ids
}

// GetEventByBegin Получить событие смену по началу события
func (e *ScheduleWorkShift) GetEventByBegin(begin int) (ScheduleShiftDayEvent, error) {
	for _, ev := range e.Events {
		if ev.Begin == begin {
			return *ev, nil
		}
	}
	return ScheduleShiftDayEvent{}, &apperrors.WorkShiftEventNotFound{}
}

// GetMaxBegin Максимальная позиция, в которую можно сдвинуть событие
func (e *ScheduleWorkShift) GetMaxBegin(newEvent ScheduleShiftDayEvent) int {
	var maxBegin int
	for _, ev := range e.Events {
		if ev.Begin > newEvent.Begin {
			maxBegin = ev.Begin - newEvent.GetLength()
			break
		}
	}

	if maxBegin == 0 {
		maxBegin = e.End - newEvent.GetLength()
	}

	return maxBegin
}

// GetMinBegin Минимальная позиция, в которую можно сдвинуть событие
func (e *ScheduleWorkShift) GetMinBegin(newEvent ScheduleShiftDayEvent) int {
	var minBegin int
	var prevEvent ScheduleShiftDayEvent
	for _, ev := range e.Events {
		if ev.Begin >= newEvent.Begin {
			break
		}
		prevEvent = *ev
	}

	if prevEvent != (ScheduleShiftDayEvent{}) {
		minBegin = prevEvent.End + 1
	}

	if minBegin == 0 {
		minBegin = e.Begin
	}

	return minBegin
}

// Valid Валидация рабочей смены
func (e *ScheduleWorkShift) Valid() error {
	if e.GetDuration() < MIN_DURATION {
		return &apperrors.WorkShiftMinDuration{MinDuration: MIN_DURATION}
	}
	if e.GetDuration() > MAX_DURATION {
		return &apperrors.WorkShiftMaxDuration{MaxDuration: MAX_DURATION}
	}

	if e.Begin < 0 || e.Begin > MaxPeriod {
		return &apperrors.WorkShiftBeginRange{
			Min: 0,
			Max: MaxPeriod,
		}
	}
	if e.End < 0 || e.End > MaxPeriod {
		return &apperrors.WorkShiftEndRange{
			Min: 0,
			Max: MaxPeriod,
		}
	}
	if e.End < e.Begin {
		return &apperrors.WorkShiftBeginMoreEnd{}
	}

	if e.Begin%3 != 0 || (e.End+1)%3 != 0 {
		return &apperrors.WorkShiftBeginEndDiv{}
	}

	err := e.validEvents()
	if err != nil {
		return err
	}

	return nil
}

// Move сдвиг рабочей смены
func (e *ScheduleWorkShift) Move(newBegin int) error {
	if e.Begin == newBegin {
		return nil
	}
	if newBegin < 0 || newBegin > MaxDayPeriod {
		return &apperrors.WorkShiftBeginRange{Min: 0, Max: MaxDayPeriod}
	}
	if newBegin%3 != 0 {
		return &apperrors.IntervalDivRange{}
	}

	changed := newBegin - e.Begin

	if changed > 0 {
		for i := len(e.Events) - 1; i >= 0; i-- {
			e.Events[i].Move(e.Events[i].Begin+changed, false)
		}
	} else {
		for i, event := range e.Events {
			e.Events[i].Move(event.Begin+changed, false)
		}
	}

	e.End = e.End + changed
	e.Begin = newBegin

	return nil
}

// MoveEvent сдвиг события внутри рабочей смены
func (e *ScheduleWorkShift) MoveEvent(oldBegin, newBegin int) error {
	if oldBegin == newBegin {
		return nil
	}
	if newBegin < 0 || newBegin > MaxPeriod {
		return &apperrors.WorkShiftEventBeginRange{Min: 0, Max: MaxPeriod}
	}

	movedEvent, err := e.GetEventByBegin(oldBegin)
	if err != nil {
		return err
	}

	newEnd := movedEvent.GetLength() + newBegin - 1

	var movedKey int
	for key, ev := range e.Events {
		if ev.ID == movedEvent.ID {
			movedKey = key
			continue
		}

		if newBegin <= ev.End && newEnd >= ev.Begin {
			return apperrors.WorkShiftEventsIntersect{}
		}
	}

	e.Events[movedKey].WorkShift = e
	e.Events[movedKey].Move(newBegin, true)
	e.Events[movedKey].GetUuid()

	return nil
}

// DeleteEvent Удалить событие
func (e *ScheduleWorkShift) DeleteEvent(id int) {
	index := -1

	for i, event := range e.Events {
		if event.ID == id {
			index = i
			break
		}
	}

	if index != -1 {
		e.Events = append(e.Events[:index], e.Events[index+1:]...)
	}
}

// validEvents Валидация событий внутри смены
func (e *ScheduleWorkShift) validEvents() error {

	for _, event := range e.Events {
		err := event.Valid()
		if err != nil {
			return err
		}

		if (event.Begin < e.Begin || event.Begin > e.End) || (event.End < e.Begin || event.End > e.End) {
			return &apperrors.WorkShiftEventOutside{}
		}
	}

	err := e.intersectEvents()

	return err
}

// Проверка пересечения событий внутри смены
func (e *ScheduleWorkShift) intersectEvents() error {

	for i := 0; i < len(e.Events); i++ {
		for j := i + 1; j < len(e.Events); j++ {
			// Проверка пересечения интервалов
			if (e.Events[i].Begin <= e.Events[j].End && e.Events[i].End >= e.Events[j].Begin) ||
				(e.Events[j].Begin <= e.Events[i].End && e.Events[j].End >= e.Events[i].Begin) {
				return apperrors.WorkShiftEventsIntersect{}
			}
		}
	}
	return nil
}

// Hash Сформировать хэш
func (e *ScheduleWorkShift) Hash() string {
	h := xxhash.New()
	binary.Write(h, binary.LittleEndian, int64(e.Begin))
	for _, event := range e.Events {
		binary.Write(h, binary.LittleEndian, int64(event.GetBegin()))
		binary.Write(h, binary.LittleEndian, int64(event.GetEnd()))
	}
	binary.Write(h, binary.LittleEndian, int64(e.End))
	return fmt.Sprintf("%016x", h.Sum64())
}

// GetBegin Начало рабочей смены в 5 минутках
func (e *ScheduleWorkShift) GetBegin() int {
	return e.Begin
}

// GetEnd Конец рабочей смены в 5 минутках
func (e *ScheduleWorkShift) GetEnd() int {
	return e.End
}

func (e *ScheduleWorkShift) GetID() int {
	return e.ID
}

// Change Изменить смену
func (e *ScheduleWorkShift) Change(newBegin, newEnd int) {
	e.Begin = newBegin
	e.End = newEnd
}

func (e *ScheduleWorkShift) IntervalToTitle() string {

	begin := e.GetBeginAsDateTime().Format(time_utils.ShortTimeLayout)
	end := e.GetEndAsDateTime().Format(time_utils.ShortTimeLayout)

	return begin + " - " + end

}

func (e *ScheduleWorkShift) EventsToMap() map[int]*ScheduleShiftDayEvent {

	mp := make(map[int]*ScheduleShiftDayEvent, len(e.Events))
	for _, event := range e.Events {
		mp[event.ID] = event
	}
	return mp

}

func (e *ScheduleWorkShift) FindEventsIntersect() *apperrors.WorkShiftEventsIntersect {

	// Сортируем события по их началу
	sort.Slice(e.Events, func(i, j int) bool {
		return e.Events[i].Begin < e.Events[j].Begin
	})

	var mpEventIDIntersect = make(map[int]struct{})

	var date time.Time

	for ix := 0; ix < len(e.Events); ix++ {

		firstEvent := e.Events[ix]
		firstEventEnd := e.Events[ix].GetEndAsDateTimeByDate(date)

		for jx := ix + 1; jx < len(e.Events); jx++ {
			secondEvent := e.Events[jx]
			secondEventBegin := e.Events[jx].GetBeginAsDateTimeByDate(date)

			isSameType := (firstEvent.EventType.IsPause() && secondEvent.EventType.IsPause()) ||
				(!firstEvent.EventType.IsPause() && !secondEvent.EventType.IsPause())

			// Если оба события одного типа и предыдущий накладывается
			if isSameType && firstEventEnd.After(secondEventBegin) {
				// Пересечения
				mpEventIDIntersect[e.Events[ix].ID] = struct{}{}
				mpEventIDIntersect[e.Events[jx].ID] = struct{}{}
			}
		}
	}

	if len(mpEventIDIntersect) != 0 {
		err := &apperrors.WorkShiftEventsIntersect{
			EventIDs: lo.MapToSlice(mpEventIDIntersect, func(key int, _ struct{}) int {
				return key
			}),
		}
		sort.Ints(err.EventIDs)
		return err
	}

	return nil
}
