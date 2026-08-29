package planned_activity_event

import (
	"slices"
	"sort"
	"time"

	"github.com/samber/lo"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity2 "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
)

func CheckEmployeeShiftRealDay(
	untestedEmp []int,
	shiftDayReal []schedule_entity.ScheduleShiftDay,
	mapMessage map[dto.MessageKey][]*dto.MessageInfo,
) (map[dto.MessageKey][]*dto.MessageInfo, []int) {
	if len(shiftDayReal) == 0 {
		mapMessage[dto.MessageEmptySchedule] = CreateMessageInfoList(untestedEmp)
		return mapMessage, nil
	}

	difference := lo.Filter(untestedEmp, func(id int, _ int) bool {
		return !lo.ContainsBy(shiftDayReal, func(u schedule_entity.ScheduleShiftDay) bool {
			return u.Shift.EmployeeID == id
		})
	})
	if len(difference) != 0 {
		mapMessage[dto.MessageEmptySchedule] = CreateMessageInfoList(difference)
	}

	untestedEmp = lo.Filter(untestedEmp, func(item int, _ int) bool {
		return !lo.Contains(difference, item)
	})

	return mapMessage, untestedEmp
}

func CheckEmpDayType(
	untestedEmp []int,
	shiftDayReal []schedule_entity.ScheduleShiftDay,
	mapMessage map[dto.MessageKey][]*dto.MessageInfo,
) (map[dto.MessageKey][]*dto.MessageInfo, []int) {

	var testedEmp []int
	for ix := range shiftDayReal {
		if shiftDayReal[ix].DayTypeID != schedule_entity.DayTypeWorkID {
			mapMessage[dto.MessageDayType] = append(mapMessage[dto.MessageDayType],
				&dto.MessageInfo{
					EmployeeID: shiftDayReal[ix].Shift.EmployeeID,
					Event:      shiftDayReal[ix].DayType.Title,
				})
			testedEmp = append(testedEmp, shiftDayReal[ix].Shift.EmployeeID)
		}
	}

	untestedEmp = lo.Filter(untestedEmp, func(item int, _ int) bool {
		return !lo.Contains(testedEmp, item)
	})

	return mapMessage, untestedEmp
}

func CheckEmpWS(operatorRealDay *schedule_entity.ScheduleShiftDay, beginAt, endAt int) int {
	var empWSDiff int
	for ix := range operatorRealDay.WorkShifts {
		if beginAt >= operatorRealDay.WorkShifts[ix].Begin &&
			endAt <= operatorRealDay.WorkShifts[ix].End {
			empWSDiff++
		}
	}
	if empWSDiff == 0 {
		return operatorRealDay.Shift.EmployeeID
	}
	return 0
}

func CheckEventExist(
	operatorRealDay *schedule_entity.ScheduleShiftDay,
	begin, end int,
	mapMessage map[dto.MessageKey][]*dto.MessageInfo,
) map[dto.MessageKey][]*dto.MessageInfo {

	var messageInfo []*dto.MessageInfo

	for _, ws := range operatorRealDay.WorkShifts {
		for _, event := range ws.Events {
			if event.Begin <= end && begin <= event.End {
				var beginAt, endAt types.ShortTime
				beginAt = types.ShortTime(period.ToTime(event.Begin))
				endAt = types.ShortTime(period.ToTime(event.End + 1))
				if operatorRealDay.Day != ws.Day.Day {
					endAt = types.ShortTime(period.ToTime(event.End))
				}
				messageInfo = append(messageInfo, &dto.MessageInfo{
					EmployeeID: operatorRealDay.Shift.EmployeeID,
					Event:      event.EventType.Title,
					Begin:      beginAt,
					End:        endAt,
				})
			}
		}
	}

	// Если уже есть пересечение с другим типом события, то про перерыв не сообщаем
	hasOtherEvent := lo.ContainsBy(messageInfo, func(info *dto.MessageInfo) bool {
		return info.Event != schedule_entity.SelectEventTypes[schedule_entity.TypePause]
	})

	if hasOtherEvent {
		messageInfo = lo.Filter(messageInfo, func(info *dto.MessageInfo, _ int) bool {
			return info.Event != schedule_entity.SelectEventTypes[schedule_entity.TypePause]
		})
	}

	mapMessage[dto.MessageEventExist] = append(mapMessage[dto.MessageEventExist], messageInfo...)

	return mapMessage
}

func CreateMessageInfoList(employeeIDs []int) []*dto.MessageInfo {
	messages := make([]*dto.MessageInfo, len(employeeIDs))
	for ix := range employeeIDs {
		messages[ix] = &dto.MessageInfo{EmployeeID: employeeIDs[ix]}
	}
	return messages
}

func CheckTransitionShift(operatorRealDays []*schedule_entity.ScheduleShiftDay, endAt time.Time) {
	// Если эта смена является днём запланированной деятельности и в предыдущем дне нет смены, то работаем с днём этой сменой
	if len(operatorRealDays) == 2 || operatorRealDays[0].Day != endAt.Truncate(24*time.Hour) {

		sort.Slice(operatorRealDays, func(i, j int) bool {
			return operatorRealDays[i].Day.Before(operatorRealDays[j].Day)
		})

		// Если предыдущая смена попадает на текущий день, добавляем в текущую смену ивенты из предыдущей
		// Если в этот день смены нет, но предыдущая заходит на него, то создаём смену и передаём в неё ивенты
		for jx := range operatorRealDays[0].WorkShifts {
			if operatorRealDays[0].WorkShifts[jx].End > schedule_entity.MaxDayPeriod {
				if len(operatorRealDays) == 1 {
					operatorRealDays = append(operatorRealDays, &schedule_entity.ScheduleShiftDay{
						Shift: operatorRealDays[0].Shift,
						Day:   operatorRealDays[0].Day,
					})
				}
				operatorRealDays[len(operatorRealDays)-1].AddWorkShiftWithRefactor(*operatorRealDays[0].WorkShifts[jx])
			}
		}
	}
}

func PreparePlannedActivityEventData(
	operatorRealDays []*schedule_entity.ScheduleShiftDay,
	plannedActivityEvent *entity.PetitionPlannedActivityEvent,
	employee *employee_entity.Employee,
	statusID int) *dto.PlannedActivityEventData {

	data := &dto.PlannedActivityEventData{
		WarningMessageMap: make(map[string][]*domain.PeriodDTO),
	}

	// Если время изменения истекло, то ничего не делаем
	if plannedActivityEvent.Begin.Before(time.Now()) {
		data.SetWarningMessageData(employee, nil)
		return data
	}

	// Если смен нет, то выводим сообщение, что деятельность попадает в нерабочую смену оператора
	if len(operatorRealDays) == 0 {
		if !slices.Contains(petition_entity2.FinalStatusList, statusID) {
			data.WarningMessageMap[plannedActivityEvent.EventType.Title] = nil
		}
		data.SetWarningMessageData(employee, nil)
		return data
	}

	CheckTransitionShift(operatorRealDays, plannedActivityEvent.End)

	paData := &plannedActivityData{
		Begin:       plannedActivityEvent.BeginTo5(),
		End:         plannedActivityEvent.EndTo5(),
		EventTypeID: plannedActivityEvent.EventTypeID,
		EventType:   plannedActivityEvent.EventType.Title,
		StatusID:    statusID,
	}

	// Получаем новые ивенты, и id тех, которые буду удалены, и сообщения о пересечениях с другими ивентами
	data = generateIntersectEvents(paData, operatorRealDays[len(operatorRealDays)-1], employee)

	return data
}

type plannedActivityData struct {
	Begin       int
	End         int
	EventTypeID int
	EventType   string
	StatusID    int
}

func generateIntersectEvents(
	data *plannedActivityData,
	operatorRealDay *schedule_entity.ScheduleShiftDay,
	employee *employee_entity.Employee,
) *dto.PlannedActivityEventData {
	eventData := &dto.PlannedActivityEventData{
		WarningMessageMap: make(map[string][]*domain.PeriodDTO),
	}

	if slices.Contains(petition_entity2.FinalStatusList, data.StatusID) {
		eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
		return eventData
	}

	// Слайс для ошибок по отсутствию рабочего времени
	var messagesNonWorkingHours []string

	// Проверяем есть ли рабочее время
	if operatorRealDay.WorkShifts == nil {
		eventData.WarningMessageMap[data.EventType] = nil
		eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
		return eventData
	}

	for _, ws := range operatorRealDay.WorkShifts {
		// Проверяем попадает ли запланированная деятельность в рабочее время
		if data.End <= ws.Begin ||
			data.Begin >= ws.End {
			messagesNonWorkingHours = append(messagesNonWorkingHours, data.EventType)
			eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
			continue
		}

		// Если запланированная деятельность начинается раньше смены
		if data.Begin < ws.Begin {
			messagesNonWorkingHours = append(messagesNonWorkingHours, data.EventType)
			eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
			continue
		}
		// Если запланированная деятельность заканчивается позже смены
		if data.End > ws.End {
			messagesNonWorkingHours = append(messagesNonWorkingHours, data.EventType)
			eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
			continue
		}

		// Запланированная деятельность без разбивки на интервалы
		workShiftEvent := schedule_entity.ScheduleShiftDayEvent{
			WorkShiftID: ws.ID,
			EventTypeID: data.EventTypeID,
			Begin:       data.Begin,
			End:         data.End,
		}

		// Делим запланированную деятельность, если на интервал попадает перерыв
		for _, event := range ws.Events {
			// Проверяем попадает ли ивент под наш интервал
			if event.Begin <= data.End && data.Begin <= event.End {
				// Удаляем ивент и сообщаем, если это не перерыв
				if !event.EventType.IsPause() {
					// Удаляем ивент
					eventData.EventIDToDelete = append(eventData.EventIDToDelete, event.ID)
					// Сообщаем
					eventData.WarningMessageMap[event.EventType.Title] = append(eventData.WarningMessageMap[event.EventType.Title], &domain.PeriodDTO{
						Begin: types.DateTime(event.GetBeginAsDateTime()),
						End:   types.DateTime(event.GetEndAsDateTime()),
					})
					continue
				}

				// Если смена предыдущего дня, то добавляем максимальный период
				eventDayBegin := event.Begin
				eventDayEnd := event.End
				if operatorRealDay.Day != ws.Day.Day {
					eventDayBegin += schedule_entity.MaxDayPeriod + 1
					eventDayEnd += schedule_entity.MaxDayPeriod
				}

				if len(eventData.WorkShiftEvents) == 0 {
					// Если начало запланированной деятельности начинается в одно время с перерывом
					if workShiftEvent.Begin >= event.Begin && workShiftEvent.Begin <= event.End {
						if workShiftEvent.End <= event.End {
							eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
							return eventData
						}
						eventData.WorkShiftEvents = append(eventData.WorkShiftEvents, schedule_entity.ScheduleShiftDayEvent{
							WorkShiftID: ws.ID,
							EventTypeID: data.EventTypeID,
							Begin:       eventDayEnd + 1,
						})
						continue
					}
					// Создаём первый ивент
					workShiftEventBegin := workShiftEvent.Begin
					if operatorRealDay.Day != ws.Day.Day {
						workShiftEventBegin += schedule_entity.MaxDayPeriod + 1
					}

					eventData.WorkShiftEvents = append(eventData.WorkShiftEvents, schedule_entity.ScheduleShiftDayEvent{
						WorkShiftID: ws.ID,
						EventTypeID: data.EventTypeID,
						Begin:       workShiftEventBegin,
						End:         eventDayBegin - 1,
					})
					if workShiftEvent.End <= event.End {
						eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)
						return eventData
					}
					// Создаём начало второго ивента
					eventData.WorkShiftEvents = append(eventData.WorkShiftEvents, schedule_entity.ScheduleShiftDayEvent{
						WorkShiftID: ws.ID,
						EventTypeID: data.EventTypeID,
						Begin:       eventDayEnd + 1,
					})
					continue
				}

				// Добавляем в предыдущий интервал начало интервала следующего ивента
				eventData.WorkShiftEvents[len(eventData.WorkShiftEvents)-1].End = eventDayBegin - 1
				if event.End < workShiftEvent.End {
					// Создаём новый ивент
					eventData.WorkShiftEvents = append(eventData.WorkShiftEvents, schedule_entity.ScheduleShiftDayEvent{
						WorkShiftID: ws.ID,
						EventTypeID: data.EventTypeID,
						Begin:       eventDayEnd + 1,
					})
				}
			}
		}

		// Если не было разбивки на интервалы делаем логику с workShiftEvent
		if eventData.WorkShiftEvents == nil {
			// Если смена предыдущего дня, то добавляем максимальный период
			if operatorRealDay.Day != ws.Day.Day {
				workShiftEvent.Begin += schedule_entity.MaxDayPeriod + 1
				workShiftEvent.End += schedule_entity.MaxDayPeriod + 1
			}
			eventData.WorkShiftEvents = append(eventData.WorkShiftEvents, workShiftEvent)
			continue
		}

		if eventData.WorkShiftEvents[len(eventData.WorkShiftEvents)-1].End == 0 {
			// Если смена предыдущего дня, то добавляем максимальный период
			eventDayEnd := workShiftEvent.End
			if operatorRealDay.Day != ws.Day.Day {
				eventDayEnd += schedule_entity.MaxDayPeriod + 1
			}

			// Добавляем в последний интервал конец интервала запланированной деятельности
			eventData.WorkShiftEvents[len(eventData.WorkShiftEvents)-1].End = eventDayEnd
		}
	}

	// Если в messagesNonWorkingHours столько же ошибок, сколько и смен в одном дне,
	// то запланированная деятельность не входит в их интервалы
	if len(messagesNonWorkingHours) == len(operatorRealDay.WorkShifts) {
		eventData.WarningMessageMap[data.EventType] = nil
	}

	eventData.SetWarningMessageData(employee, operatorRealDay.Shift.Project)

	return eventData
}
