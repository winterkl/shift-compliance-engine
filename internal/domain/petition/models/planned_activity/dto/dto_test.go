package petition_planned_activity_dto

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestCheckEmployeeSchemeRequest_Dates(t *testing.T) {
	begin := time.Date(2024, time.May, 10, 14, 30, 0, 0, time.UTC)
	end := time.Date(2024, time.May, 10, 18, 45, 0, 0, time.UTC)

	req := &CheckEmployeeSchemeRequest{
		Begin: begin,
		End:   end,
	}

	expectedStart := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)
	expectedEnd := time.Date(2024, time.May, 10, 23, 59, 59, 0, time.UTC)

	assert.Equal(t, expectedStart, req.SetStartDateToStartDay())
	assert.Equal(t, expectedEnd, req.SetEndDateToEndDay())
}

func TestCheckEmployeeSchemeRequest_Validate(t *testing.T) {
	day := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		req     *CheckEmployeeSchemeRequest
		wantErr error
	}{
		{
			name: "Success: valid request",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: []int{1, 2},
				Begin:          day.Add(9 * time.Hour),                // 09:00 (кратно 5)
				End:            day.Add(9*time.Hour + 30*time.Minute), // 09:30 (кратно 5)
			},
			wantErr: nil,
		},
		{
			name: "Fail: empty EmployeeIDList",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: nil,
				Begin:          day.Add(9 * time.Hour),
				End:            day.Add(10 * time.Hour),
			},
			wantErr: &apperrors.IsRequired{Field: "employee_id"},
		},
		{
			name: "Fail: Begin after End",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: []int{1},
				Begin:          day.Add(10 * time.Hour),
				End:            day.Add(9 * time.Hour),
			},
			wantErr: &apperrors.BeginAfterEnd{
				Begin: day.Add(10 * time.Hour),
				End:   day.Add(9 * time.Hour),
			},
		},
		{
			name: "Fail: different days (BeyondRange)",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: []int{1},
				Begin:          day.Add(9 * time.Hour),
				End:            day.Add(24 * time.Hour).Add(10 * time.Hour), // следующий день
			},
			wantErr: &apperrors.BeyondRange{},
		},
		{
			name: "Fail: Begin minute is not multiple of 5",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: []int{1},
				Begin:          day.Add(9*time.Hour + 3*time.Minute), // 09:03
				End:            day.Add(10 * time.Hour),
			},
			wantErr: &apperrors.TimeIsNotMultiple{
				Time:     day.Add(9*time.Hour + 3*time.Minute).Format(time_utils.ShortDateTimeLayout),
				Required: 5,
			},
		},
		{
			name: "Fail: End minute is not multiple of 5",
			req: &CheckEmployeeSchemeRequest{
				EmployeeIDList: []int{1},
				Begin:          day.Add(9 * time.Hour),
				End:            day.Add(9*time.Hour + 33*time.Minute), // 09:33
			},
			wantErr: &apperrors.TimeIsNotMultiple{
				Time:     day.Add(9*time.Hour + 33*time.Minute).Format(time_utils.ShortDateTimeLayout),
				Required: 5,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestNewCheckEmployeeSchemeResponse(t *testing.T) {
	mapWarning := map[MessageKey][]*MessageInfo{
		MessageDayType: {
			{EmployeeID: 1, Event: "Отпуск"},
		},
	}

	resp := NewCheckEmployeeSchemeResponse(mapWarning)
	assert.NotNil(t, resp)
	assert.Len(t, resp.Items, 1)
	assert.Equal(t, MessageDayType, resp.Items[0].WarningMessage)
	assert.Len(t, resp.Items[0].Info, 1)
	assert.Equal(t, 1, resp.Items[0].Info[0].EmployeeID)
}

func TestCreatePlannedActivityRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 99}
	day := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	validItem := &CreatePlannedActivityRequest_Item{
		Begin:       types.DateTime(day.Add(10 * time.Hour)),
		End:         types.DateTime(day.Add(11 * time.Hour)),
		EventTypeID: 1,
	}

	t.Run("Validate success", func(t *testing.T) {
		req := &CreatePlannedActivityRequest{
			EmployeeIDList: []int{10},
			Items:          []*CreatePlannedActivityRequest_Item{validItem},
			User:           user,
		}
		assert.NoError(t, req.Validate())
	})

	t.Run("Validate missing EmployeeIDList", func(t *testing.T) {
		req := &CreatePlannedActivityRequest{
			EmployeeIDList: nil,
			Items:          []*CreatePlannedActivityRequest_Item{validItem},
		}
		assert.Equal(t, &apperrors.IsRequired{Field: "employee_id"}, req.Validate())
	})

	t.Run("Validate item EventTypeID is zero", func(t *testing.T) {
		req := &CreatePlannedActivityRequest{
			EmployeeIDList: []int{10},
			Items: []*CreatePlannedActivityRequest_Item{
				{
					Begin:       types.DateTime(day.Add(10 * time.Hour)),
					End:         types.DateTime(day.Add(11 * time.Hour)),
					EventTypeID: 0,
				},
			},
		}
		assert.Equal(t, &apperrors.IsRequired{Field: "event_type_id"}, req.Validate())
	})

	t.Run("ToPetitionEntity", func(t *testing.T) {
		req := &CreatePlannedActivityRequest{User: user}
		petition := req.ToPetitionEntity()

		assert.Equal(t, user.ID, petition.AuthorID)
		assert.Equal(t, petition_entity.StatusCreated, petition.StatusID)
		assert.Equal(t, petition_entity.TypePlannedActivity, petition.TypeID)
	})

	t.Run("ToPlannedActivityEntity", func(t *testing.T) {
		req := &CreatePlannedActivityRequest{
			EmployeeIDList: []int{1, 2},
			Items:          []*CreatePlannedActivityRequest_Item{validItem},
		}

		pa := req.ToPlannedActivityEntity(555)

		assert.Equal(t, 555, pa.PetitionID)
		assert.Len(t, pa.PlannedActivityEvents, 1)
		event := pa.PlannedActivityEvents[0]
		assert.Equal(t, time.Time(validItem.Begin), event.Begin)
		assert.Equal(t, time.Time(validItem.End), event.End)
		assert.Equal(t, validItem.EventTypeID, event.EventTypeID)
		assert.Len(t, event.Employees, 2)
		assert.Equal(t, 1, event.Employees[0].ID)
		assert.Equal(t, 2, event.Employees[1].ID)
	})
}

func TestGetPlannedActivityListRequest_SetDate(t *testing.T) {
	req := &GetPlannedActivityListRequest{
		Begin: time.Date(2024, time.May, 1, 15, 30, 0, 0, time.UTC),
		End:   time.Date(2024, time.May, 5, 10, 0, 0, 0, time.UTC),
	}

	req.SetDate()

	assert.Equal(t, time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC), req.Begin)
	assert.Equal(t, time.Date(2024, time.May, 5, 23, 59, 59, 0, time.UTC), req.End)
}

func TestNewGetPlannedActivityListResponse(t *testing.T) {
	createdAt := time.Date(2024, time.May, 1, 12, 0, 0, 0, time.UTC)
	eventDate := time.Date(2024, time.May, 5, 10, 0, 0, 0, time.UTC)

	pa := &entity.PetitionPlannedActivity{
		Petition: &petition_entity.Petition{
			ID:        100,
			CreatedAt: createdAt,
			Author:    &employee_entity.Employee{Fio: "Автор А.А."},
			Status:    &petition_entity.PetitionStatus{ID: 1, Title: "В работе", Alias: "in_progress"},
			Performer: &employee_entity.Employee{Fio: "Исполнитель И.И."},
		},
		PlannedActivityEvents: []*entity.PetitionPlannedActivityEvent{
			{
				Begin:     eventDate,
				EventType: &schedule.ScheduleEventType{Title: "Обучение"},
			},
		},
	}

	responses := NewGetPlannedActivityListResponse([]*entity.PetitionPlannedActivity{pa})

	assert.Len(t, responses, 1)
	res := responses[0]
	assert.Equal(t, 100, res.PetitionID)
	assert.Equal(t, "05.05.24", res.Dates)
	assert.Equal(t, "Обучение", res.EventType)
	assert.Equal(t, "Автор А.А.", res.Author)
	assert.Equal(t, "Исполнитель И.И.", res.Performer)
	assert.Equal(t, "В работе", res.Status.Title)
}

func TestGetPlannedActivityResponse_Permission(t *testing.T) {
	perm := NewGetPlannedActivityResponse_Permission()

	assert.False(t, perm.Transitions[petition_models.Approve])
	assert.False(t, perm.Actions[petition_models.AddComment])

	perm.SetTransition(petition_models.Approve)
	perm.SetAction(petition_models.AddComment)

	assert.True(t, perm.Transitions[petition_models.Approve])
	assert.True(t, perm.Actions[petition_models.AddComment])
}

func TestWarningMessageData_And_EventData(t *testing.T) {
	emp := &employee_entity.Employee{ID: 1, Fio: "Иванов И.И."}
	proj := &project_entity.Project{ID: 10, Title: "Проект А"}

	t.Run("NewWarningMessageData with project", func(t *testing.T) {
		w := &WarningMessageData{}
		msg := &WarningMessage{EventType: "Перерыв"}
		w.NewWarningMessageData(emp, proj, msg)

		assert.Equal(t, 1, w.Employee.ID)
		assert.Equal(t, "Иванов И.И.", w.Employee.FIO)
		assert.Equal(t, 10, w.Project.ID)
		assert.Equal(t, "Проект А", w.Project.Title)
		assert.Equal(t, []*WarningMessage{msg}, w.Messages)
	})

	t.Run("NewWarningMessageData without project (nil)", func(t *testing.T) {
		w := &WarningMessageData{}
		w.NewWarningMessageData(emp, nil)

		assert.Equal(t, 1, w.Employee.ID)
		assert.Equal(t, 0, w.Project.ID)
		assert.Empty(t, w.Project.Title)
	})

	t.Run("PlannedActivityEventData SetWarningMessageData", func(t *testing.T) {
		p := &PlannedActivityEventData{
			WarningMessageMap: map[string][]*domain.PeriodDTO{
				"Обед": {},
			},
		}

		p.SetWarningMessageData(emp, proj)

		assert.NotNil(t, p.WarningMessageData)
		assert.Equal(t, 1, p.WarningMessageData.Employee.ID)
		assert.Len(t, p.WarningMessageData.Messages, 1)
		assert.Equal(t, "Обед", p.WarningMessageData.Messages[0].EventType)
	})
}

func TestNewGetPlannedActivityResponse(t *testing.T) {
	createdAt := time.Date(2024, time.May, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, time.May, 1, 11, 0, 0, 0, time.UTC)

	pa := &entity.PetitionPlannedActivity{
		Petition: &petition_entity.Petition{
			ID:        1,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
			Author: &employee_entity.Employee{
				Fio:  "Автор А.А.",
				Post: employee_entity.EmployeePost{Title: "Тимлид"},
			},
			Type:   &petition_entity.PetitionType{ID: 4, Title: "Плановая активность", Alias: "planned_activity"},
			Status: &petition_entity.PetitionStatus{ID: 1, Title: "В работе", Alias: "in_progress"},
		},
		PlannedActivityEvents: []*entity.PetitionPlannedActivityEvent{
			{
				ID:        10,
				Begin:     time.Date(2024, time.May, 5, 10, 0, 0, 0, time.UTC),
				End:       time.Date(2024, time.May, 5, 11, 0, 0, 0, time.UTC),
				EventType: &schedule.ScheduleEventType{Title: "Тестирование"},
				Employees: []*employee_entity.Employee{
					{ID: 20, Fio: "Сотрудник С.С."},
				},
			},
		},
	}

	messagesMap := map[int][]*WarningMessageData{
		10: {
			{
				Employee: struct {
					ID  int
					FIO string
				}{ID: 20, FIO: "Сотрудник С.С."},
				Project: struct {
					ID    int
					Title string
				}{ID: 1, Title: "Проект Тест"},
			},
		},
	}

	user := &domain.UserIdentity{ID: 99}
	perm := NewGetPlannedActivityResponse_Permission()

	resp := NewGetPlannedActivityResponse(pa, perm, user, messagesMap)

	assert.Equal(t, 1, resp.ID)
	assert.Equal(t, "Автор А.А.", resp.Author)
	assert.Equal(t, "Тимлид", resp.AuthorPost)
	assert.Equal(t, "Плановая активность", resp.Type.Title)
	assert.Equal(t, "В работе", resp.Status.Title)
	assert.Len(t, resp.PlannedActivity, 1)
	assert.Equal(t, "Сотрудник С.С.", resp.PlannedActivity[0].Employee)
	assert.Equal(t, "Тестирование", resp.PlannedActivity[0].EventType)
}
