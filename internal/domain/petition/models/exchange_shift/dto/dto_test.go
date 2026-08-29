package petition_exchange_shift_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func ptrInt(v int) *int {
	return &v
}

func TestGetExchangeShiftInfoRequest_Validate(t *testing.T) {
	validDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		req     *GetExchangeShiftInfoRequest
		wantErr error
	}{
		{
			name: "Valid request",
			req: &GetExchangeShiftInfoRequest{
				Date:       validDate,
				EmployeeID: 10,
			},
			wantErr: nil,
		},
		{
			name: "Date is zero",
			req: &GetExchangeShiftInfoRequest{
				Date:       time.Time{},
				EmployeeID: 10,
			},
			wantErr: &apperrors.IsRequired{Field: "date"},
		},
		{
			name: "EmployeeID is zero or negative",
			req: &GetExchangeShiftInfoRequest{
				Date:       validDate,
				EmployeeID: 0,
			},
			wantErr: &apperrors.InvalidValue{Field: "employee_id"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestCreateExchangeShiftRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 42}
	dayItem := &petition_models.DayItem{ID: 1}

	t.Run("Validate", func(t *testing.T) {
		assert.NoError(t, (&CreateExchangeShiftRequest{EmployeeID: 10, ExchangeDay: dayItem, Comment: "test"}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "employee_id"}, (&CreateExchangeShiftRequest{EmployeeID: 0, ExchangeDay: dayItem, Comment: "test"}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "exchange_day"}, (&CreateExchangeShiftRequest{EmployeeID: 10, ExchangeDay: nil, Comment: "test"}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "comment"}, (&CreateExchangeShiftRequest{EmployeeID: 10, ExchangeDay: dayItem, Comment: ""}).Validate())
	})

	t.Run("ToPetitionEntity", func(t *testing.T) {
		req := &CreateExchangeShiftRequest{User: user}
		petition := req.ToPetitionEntity()

		assert.Equal(t, user.ID, petition.AuthorID)
		assert.Equal(t, petition_entity.StatusWaitingExchange, petition.StatusID)
		assert.Equal(t, petition_entity.TypeExchangeShift, petition.TypeID)
	})

	t.Run("ToPetitionExchangeEntity", func(t *testing.T) {
		req := &CreateExchangeShiftRequest{EmployeeID: 15}
		entity := req.ToPetitionExchangeEntity(100)

		assert.Equal(t, 100, entity.PetitionID)
		assert.Equal(t, 15, entity.OperatorID)
	})
}

func TestGetExistPetitionRequest_Validate(t *testing.T) {
	assert.NoError(t, (&GetExistPetitionRequest{ScheduleShiftDayID: 1, EmployeeID: 2}).Validate())
	assert.Equal(t, &apperrors.InvalidValue{Field: "schedule_shift_day_id"}, (&GetExistPetitionRequest{ScheduleShiftDayID: 0, EmployeeID: 2}).Validate())
	assert.Equal(t, &apperrors.InvalidValue{Field: "employee_id"}, (&GetExistPetitionRequest{ScheduleShiftDayID: 1, EmployeeID: 0}).Validate())
}

func TestNewGetExistPetitionResponse(t *testing.T) {
	targetDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	employeeID := 10
	clientDomain := "https://wfm.example.com"

	t.Run("Empty exchangeShifts with expired limit returns LimitExpired", func(t *testing.T) {
		res := NewGetExistPetitionResponse(nil, employeeID, targetDate, ptrInt(0), clientDomain)
		assert.NotNil(t, res)
		assert.Equal(t, 2, res.TypeID) // LimitExpired = 2
	})

	t.Run("Empty exchangeShifts with positive limit returns nil", func(t *testing.T) {
		res := NewGetExistPetitionResponse(nil, employeeID, targetDate, ptrInt(5), clientDomain)
		assert.Nil(t, res)
	})

	t.Run("Author has open petition on target date returns ExistDayPetition", func(t *testing.T) {
		exchangeShift := &petition_exchange_shift_entity.PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       1,
				AuthorID: employeeID,
				StatusID: petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{
						Days: []*schedule_entity.ScheduleShiftDay{
							{ID: 100, Day: targetDate},
						},
					},
				},
			},
		}

		res := NewGetExistPetitionResponse([]*petition_exchange_shift_entity.PetitionExchangeShift{exchangeShift}, employeeID, targetDate, ptrInt(5), clientDomain)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.TypeID) // ExistDayPetition = 1
		assert.Len(t, res.Items, 1)
		assert.Equal(t, 1, res.Items[0].PetitionID)
	})

	t.Run("Participant has active response on target date returns ExistDayPetition", func(t *testing.T) {
		exchangeShift := &petition_exchange_shift_entity.PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       2,
				AuthorID: 999, // другой автор
				StatusID: petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{Days: []*schedule_entity.ScheduleShiftDay{{Day: targetDate}}},
				},
			},
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{
				{
					StatusID: petition_exchange_shift_entity.WaitExchangeStatus, // не в BadExchangeStatuses
					ScheduleShift: &schedule_entity.ScheduleShift{
						EmployeeID: employeeID,
						Days:       []*schedule_entity.ScheduleShiftDay{{ID: 200, Day: targetDate}},
					},
				},
			},
		}

		res := NewGetExistPetitionResponse([]*petition_exchange_shift_entity.PetitionExchangeShift{exchangeShift}, employeeID, targetDate, ptrInt(5), clientDomain)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.TypeID)
		assert.Len(t, res.Items, 1)
	})

	t.Run("Participant response is cancelled (BadExchangeStatuses) is ignored", func(t *testing.T) {
		exchangeShift := &petition_exchange_shift_entity.PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       3,
				AuthorID: 999,
				StatusID: petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{Days: []*schedule_entity.ScheduleShiftDay{{Day: targetDate}}},
				},
			},
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{
				{
					StatusID: petition_exchange_shift_entity.CancelExchangeStatus, // BadExchangeStatus
					ScheduleShift: &schedule_entity.ScheduleShift{
						EmployeeID: employeeID,
						Days:       []*schedule_entity.ScheduleShiftDay{{ID: 300, Day: targetDate}},
					},
				},
			},
		}

		res := NewGetExistPetitionResponse([]*petition_exchange_shift_entity.PetitionExchangeShift{exchangeShift}, employeeID, targetDate, ptrInt(5), clientDomain)
		assert.Nil(t, res)
	})
}

func TestTransitionParticipateRequest_VerifyUserAccess(t *testing.T) {
	ownerID := 10
	authorID := 20

	t.Run("ParticipateActionCancel", func(t *testing.T) {
		reqOwner := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: ownerID}}
		assert.NoError(t, reqOwner.VerifyUserAccess(ownerID, authorID, ParticipateActionCancel))

		reqSystem := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: 99, Login: employee_entity.SystemEmployeeLogin}}
		assert.NoError(t, reqSystem.VerifyUserAccess(ownerID, authorID, ParticipateActionCancel))

		reqForeign := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: 99, Login: "user"}}
		assert.Equal(t, &apperrors.AccessDenied{}, reqForeign.VerifyUserAccess(ownerID, authorID, ParticipateActionCancel))
	})

	t.Run("ParticipateActionAccept", func(t *testing.T) {
		reqAuthor := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: authorID}}
		assert.NoError(t, reqAuthor.VerifyUserAccess(ownerID, authorID, ParticipateActionAccept))

		reqForeign := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: 99}}
		assert.Equal(t, &apperrors.AccessDenied{}, reqForeign.VerifyUserAccess(ownerID, authorID, ParticipateActionAccept))
	})

	t.Run("ParticipateActionRefuse", func(t *testing.T) {
		reqAuthor := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: authorID}}
		assert.NoError(t, reqAuthor.VerifyUserAccess(ownerID, authorID, ParticipateActionRefuse))

		reqForeign := &TransitionParticipateRequest{User: &domain.UserIdentity{ID: 99}}
		assert.Equal(t, &apperrors.AccessDenied{}, reqForeign.VerifyUserAccess(ownerID, authorID, ParticipateActionRefuse))
	})
}

func TestGetExchangeShiftListRequest(t *testing.T) {
	t.Run("Validate", func(t *testing.T) {
		reqValid := &GetExchangeShiftListRequest{
			StatusIDList: []petition_entity.StatusID{petition_entity.StatusWaitingExchange},
		}
		assert.NoError(t, reqValid.Validate())

		reqInvalid := &GetExchangeShiftListRequest{
			StatusIDList: []petition_entity.StatusID{petition_entity.StatusInProgress}, // InProgress не входит в ExchangeStatuses
		}
		assert.Equal(t, &apperrors.InvalidValue{Field: "status_id"}, reqInvalid.Validate())
	})

	t.Run("StartEndOfDay", func(t *testing.T) {
		begin := time.Date(2024, time.May, 1, 10, 0, 0, 0, time.UTC)
		end := time.Date(2024, time.May, 2, 18, 0, 0, 0, time.UTC)

		req := &GetExchangeShiftListRequest{
			PetitionBeginAt: begin,
			PetitionEndAt:   end,
			ScheduleBeginAt: begin,
			ScheduleEndAt:   end,
		}
		req.StartEndOfDay()

		assert.Equal(t, time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC), req.PetitionBeginAt)
		assert.Equal(t, time.Date(2024, time.May, 2, 23, 59, 59, 0, time.UTC), req.PetitionEndAt)
	})
}

func TestGetExchangeShiftRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	t.Run("Validate", func(t *testing.T) {
		assert.NoError(t, (&GetExchangeShiftRequest{ID: 1, User: user}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "id"}, (&GetExchangeShiftRequest{ID: 0, User: user}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "user"}, (&GetExchangeShiftRequest{ID: 1, User: nil}).Validate())
	})

	t.Run("VerifyUserAccess", func(t *testing.T) {
		exchangeShift := &petition_exchange_shift_entity.PetitionExchangeShift{
			OperatorID: 10,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{
				{ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 20}},
			},
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{ProjectID: 100},
				},
			},
		}

		// 1. Руководящая роль (RoleAdmin)
		reqAdmin := &GetExchangeShiftRequest{User: &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleAdmin}}
		assert.NoError(t, reqAdmin.VerifyUserAccess(exchangeShift, nil))

		// 2. Оператор заявки
		reqOperator := &GetExchangeShiftRequest{User: &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}}
		assert.NoError(t, reqOperator.VerifyUserAccess(exchangeShift, nil))

		// 3. Участник обмена
		reqParticipant := &GetExchangeShiftRequest{User: &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleOp}}
		assert.NoError(t, reqParticipant.VerifyUserAccess(exchangeShift, nil))

		// 4. Доступ по совпадению проекта (ProjectID)
		reqProjectMatch := &GetExchangeShiftRequest{User: &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleOp}}
		assert.NoError(t, reqProjectMatch.VerifyUserAccess(exchangeShift, []int{100, 200}))

		// 5. Чужой сотрудник без совпадений
		reqDenied := &GetExchangeShiftRequest{User: &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleOp}}
		assert.Equal(t, &apperrors.AccessDenied{}, reqDenied.VerifyUserAccess(exchangeShift, []int{300}))
	})
}

func TestGetExchangeShiftResponse_Permission(t *testing.T) {
	perm := NewGetExchangeShiftResponse_Permission()

	assert.False(t, perm.Transitions[petition_models.Cancel])
	assert.False(t, perm.Actions[petition_models.AddComment])

	perm.SetTransition(petition_models.Cancel)
	perm.SetAction(petition_models.AddComment)

	assert.True(t, perm.Transitions[petition_models.Cancel])
	assert.True(t, perm.Actions[petition_models.AddComment])
}

func TestNewExchangeOperatorInfo(t *testing.T) {
	emp := &employee_entity.Employee{
		ID:       10,
		Fio:      "Иванов И.И.",
		Fte:      "0.5",
		Post:     employee_entity.EmployeePost{Title: "Оператор"},
		Location: employee_entity.EmployeeLocation{Title: "Москва"},
	}
	proj := &project_entity.Project{
		ID:    1,
		Title: "Проект А",
	}

	info := NewExchangeOperatorInfo(emp, proj, 100, 40.0, nil)

	assert.Equal(t, 10, info.ID)
	assert.Equal(t, "Иванов И.И.", info.FIO)
	assert.Equal(t, "Оператор", info.Post)
	assert.Equal(t, "Москва", info.Location)
	assert.Equal(t, "Проект А", info.Project)
	assert.Equal(t, 1, info.ProjectID)
	assert.Equal(t, 50, info.Rate) // 100 * 0.5 = 50
	assert.Equal(t, 40.0, info.TotalHours)
	assert.Nil(t, info.ExchangeTotalHours)
}

func TestGetExchangeShiftResponse_Intervals(t *testing.T) {
	t1 := types.ShortTime(time.Date(1, 1, 1, 8, 0, 0, 0, time.UTC))
	t2 := types.ShortTime(time.Date(1, 1, 1, 17, 0, 0, 0, time.UTC))

	shift := &getExchangeShiftResponse_ShiftItem{
		TimeStart: t1,
		TimeEnd:   t2,
	}
	expectedShiftInterval := time.Time(t1).Format(time_utils.ShortTimeLayout) + " — " + time.Time(t2).Format(time_utils.ShortTimeLayout)
	assert.Equal(t, expectedShiftInterval, shift.GetInterval())

	dayDate := types.Date(time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC))
	day := &getExchangeShiftResponse_DayItem{
		Date:   &getExchangeShiftResponse_DateItem{Day: dayDate},
		Shifts: []*getExchangeShiftResponse_ShiftItem{shift},
	}
	expectedDayInterval := "01.05.24 " + expectedShiftInterval
	assert.Equal(t, expectedDayInterval, day.GetInterval())
}
