package planned_activity_event

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity2 "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

func TestCheckEmployeeShiftRealDay(t *testing.T) {
	t.Run("Empty real shifts -> all get MessageEmptySchedule", func(t *testing.T) {
		untested := []int{1, 2}
		mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)

		resMap, resUntested := CheckEmployeeShiftRealDay(untested, nil, mapMsg)

		assert.Nil(t, resUntested)
		assert.Len(t, resMap[dto.MessageEmptySchedule], 2)
	})

	t.Run("Partial shifts -> missing get MessageEmptySchedule", func(t *testing.T) {
		untested := []int{1, 2, 3}
		shifts := []schedule_entity.ScheduleShiftDay{
			{Shift: &schedule_entity.ScheduleShift{EmployeeID: 1}},
			{Shift: &schedule_entity.ScheduleShift{EmployeeID: 3}},
		}
		mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)

		resMap, resUntested := CheckEmployeeShiftRealDay(untested, shifts, mapMsg)

		assert.Equal(t, []int{1, 3}, resUntested)
		assert.Len(t, resMap[dto.MessageEmptySchedule], 1)
		assert.Equal(t, 2, resMap[dto.MessageEmptySchedule][0].EmployeeID)
	})
}

func TestCheckEmpDayType(t *testing.T) {
	untested := []int{1, 2}
	shifts := []schedule_entity.ScheduleShiftDay{
		{
			Shift:     &schedule_entity.ScheduleShift{EmployeeID: 1},
			DayTypeID: schedule_entity.DayTypeWorkID, // Рабочий день
		},
		{
			Shift:     &schedule_entity.ScheduleShift{EmployeeID: 2},
			DayTypeID: schedule_entity.DayTypeDayOffID, // Выходной
			DayType:   &schedule_entity.ScheduleDayType{Title: "Выходной"},
		},
	}
	mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)

	resMap, resUntested := CheckEmpDayType(untested, shifts, mapMsg)

	// Сотрудник 2 отсеялся из-за нерабочего типа дня
	assert.Equal(t, []int{1}, resUntested)
	assert.Len(t, resMap[dto.MessageDayType], 1)
	assert.Equal(t, 2, resMap[dto.MessageDayType][0].EmployeeID)
	assert.Equal(t, "Выходной", resMap[dto.MessageDayType][0].Event)
}

func TestCheckEmpWS(t *testing.T) {
	day := &schedule_entity.ScheduleShiftDay{
		Shift: &schedule_entity.ScheduleShift{EmployeeID: 42},
		WorkShifts: []*schedule_entity.ScheduleWorkShift{
			{Begin: 100, End: 200},
		},
	}

	// 1. Деятельность полностью попадает внутрь смены -> возвращает 0 (ошибки нет)
	assert.Equal(t, 0, CheckEmpWS(day, 110, 190))
	assert.Equal(t, 0, CheckEmpWS(day, 100, 200)) // граничные значения

	// 2. Деятельность не попадает в смену -> возвращает ID сотрудника
	assert.Equal(t, 42, CheckEmpWS(day, 90, 150))  // начинается раньше
	assert.Equal(t, 42, CheckEmpWS(day, 150, 210)) // заканчивается позже
}

func TestCheckEventExist(t *testing.T) {
	testDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	day := &schedule_entity.ScheduleShiftDay{
		Day:   testDate,
		Shift: &schedule_entity.ScheduleShift{EmployeeID: 10},
	}

	pauseType := &schedule_entity.ScheduleEventType{
		ID:    schedule_entity.PauseEventTypeID,
		Name:  schedule_entity.TypePause,
		Title: "Перерыв",
	}
	trainingType := &schedule_entity.ScheduleEventType{
		ID:    schedule_entity.TrainingEventTypeID,
		Title: "Тренинг",
	}

	ws := &schedule_entity.ScheduleWorkShift{
		Day:   day,
		Begin: 96,
		End:   200,
		Events: []*schedule_entity.ScheduleShiftDayEvent{
			{
				Begin:     100,
				End:       110,
				EventType: pauseType,
			},
			{
				Begin:     120,
				End:       140,
				EventType: trainingType,
			},
		},
	}
	day.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}

	t.Run("Overlaps only with Pause -> Pause is reported", func(t *testing.T) {
		mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)
		// Пересекается с [100, 110]
		res := CheckEventExist(day, 105, 115, mapMsg)

		assert.Len(t, res[dto.MessageEventExist], 1)
		assert.Equal(t, "Перерыв", res[dto.MessageEventExist][0].Event)
	})

	t.Run("Overlaps with Training and Pause -> Pause is filtered out", func(t *testing.T) {
		mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)
		// Пересекается и с перерывом [100, 110], и с тренингом [120, 140]
		res := CheckEventExist(day, 105, 130, mapMsg)

		assert.Len(t, res[dto.MessageEventExist], 1)
		assert.Equal(t, "Тренинг", res[dto.MessageEventExist][0].Event)
	})

	t.Run("No overlaps -> empty message list", func(t *testing.T) {
		mapMsg := make(map[dto.MessageKey][]*dto.MessageInfo)
		// Интервал [150, 180] свободен
		res := CheckEventExist(day, 150, 180, mapMsg)

		assert.Empty(t, res[dto.MessageEventExist])
	})
}

func TestCheckTransitionShift(t *testing.T) {
	day1 := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2024, time.May, 2, 0, 0, 0, 0, time.UTC)

	// Смена, выходящая за границы суток (End > MaxDayPeriod = 287)
	wsOvernight := &schedule_entity.ScheduleWorkShift{
		Begin: 200,
		End:   350, // Переходит на следующий день
	}

	shiftDay1 := &schedule_entity.ScheduleShiftDay{
		Day:        day1,
		WorkShifts: []*schedule_entity.ScheduleWorkShift{wsOvernight},
	}
	shiftDay2 := &schedule_entity.ScheduleShiftDay{
		Day: day2,
	}

	days := []*schedule_entity.ScheduleShiftDay{shiftDay1, shiftDay2}

	CheckTransitionShift(days, day2)

	// Во второй день должна добавиться сглаженная смена
	assert.Len(t, shiftDay2.WorkShifts, 1)
	assert.Equal(t, 0, shiftDay2.WorkShifts[0].Begin)
	assert.Equal(t, 350-schedule_entity.MaxDayPeriod, shiftDay2.WorkShifts[0].End)
}

func TestPreparePlannedActivityEventData(t *testing.T) {
	emp := &employee_entity.Employee{ID: 1, Fio: "Сотрудник"}
	trainingType := &schedule_entity.ScheduleEventType{
		ID:    schedule_entity.TrainingEventTypeID,
		Title: "Тренинг",
	}
	pauseType := &schedule_entity.ScheduleEventType{
		ID:    schedule_entity.PauseEventTypeID,
		Name:  schedule_entity.TypePause,
		Title: "Перерыв",
	}

	// Фиксируем будущую дату строго в UTC
	now := time.Now().UTC().Add(48 * time.Hour)
	futureDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	t.Run("Expired activity (Begin before now) returns empty data", func(t *testing.T) {
		pastEvent := &entity.PetitionPlannedActivityEvent{
			Begin: time.Now().Add(-2 * time.Hour),
			End:   time.Now().Add(-1 * time.Hour),
		}

		data := PreparePlannedActivityEventData(nil, pastEvent, emp, petition_entity2.StatusInProgress)
		assert.NotNil(t, data)
		assert.Empty(t, data.WorkShiftEvents)
		assert.Empty(t, data.WarningMessageMap)
	})

	t.Run("No real days -> sets warning in intermediate status", func(t *testing.T) {
		futureEvent := &entity.PetitionPlannedActivityEvent{
			Begin:     futureDay.Add(8 * time.Hour),
			End:       futureDay.Add(10 * time.Hour),
			EventType: trainingType,
		}

		data := PreparePlannedActivityEventData(nil, futureEvent, emp, petition_entity2.StatusInProgress)
		assert.NotNil(t, data)
		_, exists := data.WarningMessageMap["Тренинг"]
		assert.True(t, exists)
	})

	t.Run("Normal flow: activity inside work shift without events", func(t *testing.T) {
		futureEvent := &entity.PetitionPlannedActivityEvent{
			Begin:       futureDay.Add(8 * time.Hour),
			End:         futureDay.Add(10 * time.Hour),
			EventTypeID: trainingType.ID,
			EventType:   trainingType,
		}

		realDay := &schedule_entity.ScheduleShiftDay{
			Day: futureDay,
			Shift: &schedule_entity.ScheduleShift{
				Project: &project_entity.Project{ID: 10, Title: "Проект"},
			},
		}
		ws := &schedule_entity.ScheduleWorkShift{
			ID:    1,
			Day:   realDay,
			Begin: 80, // [80, 200] покрывает [96, 119]
			End:   200,
		}
		realDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}

		data := PreparePlannedActivityEventData([]*schedule_entity.ScheduleShiftDay{realDay}, futureEvent, emp, petition_entity2.StatusInProgress)

		assert.NotNil(t, data)
		assert.Len(t, data.WorkShiftEvents, 1)
		assert.Equal(t, 1, data.WorkShiftEvents[0].WorkShiftID)
		assert.Equal(t, futureEvent.BeginTo5(), data.WorkShiftEvents[0].Begin)
		assert.Equal(t, futureEvent.EndTo5(), data.WorkShiftEvents[0].End)
	})

	t.Run("Activity overlaps Pause -> splits activity into two intervals", func(t *testing.T) {
		futureEvent := &entity.PetitionPlannedActivityEvent{
			Begin:       futureDay.Add(8 * time.Hour),  // slot 96 (08:00 UTC)
			End:         futureDay.Add(10 * time.Hour), // slot 120 - 1 = 119 (10:00 UTC)
			EventTypeID: trainingType.ID,
			EventType:   trainingType,
		}

		realDay := &schedule_entity.ScheduleShiftDay{
			Day: futureDay,
			Shift: &schedule_entity.ScheduleShift{
				Project: &project_entity.Project{ID: 10, Title: "Проект"},
			},
		}
		ws := &schedule_entity.ScheduleWorkShift{
			ID:    1,
			Day:   realDay,
			Begin: 80,
			End:   200,
		}

		// Перерыв строго внутри интервала [96, 119]: [105, 110]
		pauseEvent := &schedule_entity.ScheduleShiftDayEvent{
			ID:        5,
			Begin:     105,
			End:       110,
			EventType: pauseType,
			WorkShift: ws,
		}
		ws.Events = []*schedule_entity.ScheduleShiftDayEvent{pauseEvent}
		realDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}

		data := PreparePlannedActivityEventData([]*schedule_entity.ScheduleShiftDay{realDay}, futureEvent, emp, petition_entity2.StatusInProgress)

		// Деятельность корректно делится на 2 куска
		assert.Len(t, data.WorkShiftEvents, 2)
		// Первый кусок: [96, 104]
		assert.Equal(t, 96, data.WorkShiftEvents[0].Begin)
		assert.Equal(t, 104, data.WorkShiftEvents[0].End)
		// Второй кусок: [111, 119]
		assert.Equal(t, 111, data.WorkShiftEvents[1].Begin)
		assert.Equal(t, 119, data.WorkShiftEvents[1].End)
	})

	t.Run("Activity overlaps non-pause event -> marks event for deletion and warns", func(t *testing.T) {
		futureEvent := &entity.PetitionPlannedActivityEvent{
			Begin:       futureDay.Add(8 * time.Hour),  // slot 96
			End:         futureDay.Add(10 * time.Hour), // slot 119
			EventTypeID: trainingType.ID,
			EventType:   trainingType,
		}

		realDay := &schedule_entity.ScheduleShiftDay{
			Day: futureDay,
			Shift: &schedule_entity.ScheduleShift{
				Project: &project_entity.Project{ID: 10, Title: "Проект"},
			},
		}
		ws := &schedule_entity.ScheduleWorkShift{
			ID:    1,
			Day:   realDay,
			Begin: 80,
			End:   200,
		}

		// Событие внутри [96, 119]: [100, 115]
		otherEvent := &schedule_entity.ScheduleShiftDayEvent{
			ID:    77,
			Begin: 100,
			End:   115,
			EventType: &schedule_entity.ScheduleEventType{
				ID:    schedule_entity.CoachingEventTypeID,
				Title: "Коучинг",
			},
			WorkShift: ws,
		}
		ws.Events = []*schedule_entity.ScheduleShiftDayEvent{otherEvent}
		realDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}

		data := PreparePlannedActivityEventData([]*schedule_entity.ScheduleShiftDay{realDay}, futureEvent, emp, petition_entity2.StatusInProgress)

		assert.Contains(t, data.EventIDToDelete, 77)
		_, exists := data.WarningMessageMap["Коучинг"]
		assert.True(t, exists)
	})
}
