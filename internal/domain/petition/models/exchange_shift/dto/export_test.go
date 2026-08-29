package petition_exchange_shift_dto

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

func TestExchangeShiftExport_GetFileName(t *testing.T) {
	exporter := ExchangeShiftExport{}
	fileName := exporter.GetFileName()

	assert.True(t, strings.HasPrefix(fileName, "Заявки на обмен сменами-"))
	assert.True(t, strings.HasSuffix(fileName, ".xlsx"))
}

func TestExchangeShiftExport_GetHeader(t *testing.T) {
	exporter := ExchangeShiftExport{}
	assert.Equal(t, petitionExportHeader, exporter.GetHeader())
	assert.Len(t, exporter.GetHeader(), 8)
}

func TestExchangeShiftExport_GetColumnWidth(t *testing.T) {
	exporter := ExchangeShiftExport{}
	widths := exporter.GetColumnWidth()

	assert.Len(t, widths, 8)
	assert.Equal(t, float64(10), widths[1]) // ID
	assert.Equal(t, float64(60), widths[2]) // Проект
	assert.Equal(t, float64(15), widths[3]) // Площадка
	assert.Equal(t, float64(25), widths[4]) // Создано
	assert.Equal(t, float64(30), widths[5]) // Смена для обмена
	assert.Equal(t, float64(30), widths[6]) // Автор
	assert.Equal(t, float64(15), widths[7]) // Статус
	assert.Equal(t, float64(30), widths[8]) // Планировщик / Ответственный
}

func TestExchangeShiftExport_GeIterator(t *testing.T) {
	createdAt := time.Date(2024, time.May, 20, 12, 15, 30, 0, time.UTC)
	dayDate := time.Date(2024, time.May, 25, 0, 0, 0, 0, time.UTC)

	authorDay := &schedule_entity.ScheduleShiftDay{
		Day: dayDate, // без WorkShifts вернет просто дату
	}

	exchangeWithPerformer := &petition_exchange_shift_entity.PetitionExchangeShift{
		Operator: &employee_entity.Employee{
			Location: employee_entity.EmployeeLocation{Title: "Москва"},
		},
		Petition: &petition_entity.Petition{
			ID:          1,
			CreatedAt:   createdAt,
			Author:      &employee_entity.Employee{Fio: "Иванов Иван"},
			Status:      &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
			PerformerID: 10,
			Performer:   &employee_entity.Employee{Fio: "Петров Петр"},
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Project: &project_entity.Project{Title: "Проект 1"},
					Days:    []*schedule_entity.ScheduleShiftDay{authorDay},
				},
			},
		},
	}

	exchangeWithoutPerformer := &petition_exchange_shift_entity.PetitionExchangeShift{
		Operator: &employee_entity.Employee{
			Location: employee_entity.EmployeeLocation{Title: "Казань"},
		},
		Petition: &petition_entity.Petition{
			ID:          2,
			CreatedAt:   createdAt,
			Author:      &employee_entity.Employee{Fio: "Сидоров Сидор"},
			Status:      &petition_entity.PetitionStatus{Title: "В работе"},
			PerformerID: 0, // Без ответственного
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Project: &project_entity.Project{Title: "Проект 2"},
					Days:    []*schedule_entity.ScheduleShiftDay{authorDay},
				},
			},
		},
	}

	exporter := ExchangeShiftExport{
		ExchangeList: []*petition_exchange_shift_entity.PetitionExchangeShift{
			exchangeWithPerformer,
			exchangeWithoutPerformer,
		},
	}

	t.Run("Iterates through all rows and correctly populates fields", func(t *testing.T) {
		var rows [][]any
		var indices []int

		for idx, row := range exporter.GeIterator() {
			indices = append(indices, idx)
			rows = append(rows, row)
		}

		assert.Equal(t, []int{0, 1}, indices)
		assert.Len(t, rows, 2)

		// Строка 1: с исполнителем
		assert.Equal(t, []any{
			1,
			"Проект 1",
			"Москва",
			createdAt.Format("02.01.2006 15:04:23"),
			authorDay.GetRangeTitle(),
			"Иванов Иван",
			"Ожидает обмена",
			"Петров Петр",
		}, rows[0])

		// Строка 2: без исполнителя (колонка 8 пустая)
		assert.Equal(t, []any{
			2,
			"Проект 2",
			"Казань",
			createdAt.Format("02.01.2006 15:04:23"),
			authorDay.GetRangeTitle(),
			"Сидоров Сидор",
			"В работе",
			"",
		}, rows[1])
	})

	t.Run("Early break stops iteration", func(t *testing.T) {
		count := 0
		for range exporter.GeIterator() {
			count++
			break
		}
		assert.Equal(t, 1, count)
	})

	t.Run("Empty exchange list yields nothing", func(t *testing.T) {
		emptyExporter := ExchangeShiftExport{ExchangeList: nil}
		count := 0
		for range emptyExporter.GeIterator() {
			count++
		}
		assert.Equal(t, 0, count)
	})
}
