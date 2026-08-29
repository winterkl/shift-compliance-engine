package petition_correction_schedule_dto

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestGetInfoCorrectScheduleRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     *GetInfoCorrectScheduleRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			req: &GetInfoCorrectScheduleRequest{
				EmployeeID: 10,
				Dates:      []time.Time{time.Now()},
			},
			wantErr: false,
		},
		{
			name: "Missing EmployeeID and Dates",
			req: &GetInfoCorrectScheduleRequest{
				EmployeeID: 0,
				Dates:      nil,
			},
			wantErr: true,
		},
		{
			name: "Missing only Dates",
			req: &GetInfoCorrectScheduleRequest{
				EmployeeID: 10,
				Dates:      []time.Time{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCreateChangeScheduleRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 42}
	req := &CreateChangeScheduleRequest{
		EmployeeID: 10,
		Comment:    "Смена графика",
		User:       user,
		Days: []*petition_models.DayItem{
			{ID: 1, Date: types.Date(time.Now()), DayType: schedule.DayTypeWorkID},
		},
	}

	t.Run("Validate success", func(t *testing.T) {
		assert.NoError(t, req.Validate())
	})

	t.Run("Validate missing fields", func(t *testing.T) {
		invalidReq := &CreateChangeScheduleRequest{
			EmployeeID: 0,
			Days:       nil,
		}
		assert.Error(t, invalidReq.Validate())
	})

	t.Run("ToPetitionEntity", func(t *testing.T) {
		petition := req.ToPetitionEntity()
		assert.Equal(t, user.ID, petition.AuthorID)
		assert.Equal(t, petition_entity.StatusCreated, petition.StatusID)
		assert.Equal(t, petition_entity.TypeChangeSchedule, petition.TypeID)
	})

	t.Run("ToPetitionCorrectEntity", func(t *testing.T) {
		petitionID := 100
		correct := req.ToPetitionCorrectEntity(petitionID)
		assert.Equal(t, petitionID, correct.PetitionID)
		assert.Equal(t, req.EmployeeID, correct.OperatorID)
	})
}

func TestCreateSideScheduleRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 77}
	req := &CreateSideScheduleRequest{
		EmployeeID: 15,
		Comment:    "Подработка",
		User:       user,
		Days: []*petition_models.DayItem{
			{ID: 1, Date: types.Date(time.Now()), DayType: schedule.DayTypeWorkID},
		},
	}

	t.Run("Validate success", func(t *testing.T) {
		assert.NoError(t, req.Validate())
	})

	t.Run("Validate missing fields", func(t *testing.T) {
		invalidReq := &CreateSideScheduleRequest{}
		assert.Error(t, invalidReq.Validate())
	})

	t.Run("ToPetitionEntity", func(t *testing.T) {
		petition := req.ToPetitionEntity()
		assert.Equal(t, user.ID, petition.AuthorID)
		assert.Equal(t, petition_entity.StatusCreated, petition.StatusID)
		assert.Equal(t, petition_entity.TypeSideSchedule, petition.TypeID)
	})

	t.Run("ToPetitionCorrectEntity", func(t *testing.T) {
		petitionID := 200
		correct := req.ToPetitionCorrectEntity(petitionID)
		assert.Equal(t, petitionID, correct.PetitionID)
		assert.Equal(t, req.EmployeeID, correct.OperatorID)
	})
}

func TestGetCorrectionScheduleListRequest(t *testing.T) {
	t.Run("Validate allowed types", func(t *testing.T) {
		req := &GetCorrectionScheduleListRequest{
			TypeIDList: []petition_entity.TypeID{
				petition_entity.TypeChangeSchedule,
				petition_entity.TypeSideSchedule,
			},
		}
		assert.NoError(t, req.Validate())
	})

	t.Run("Validate invalid type returns error", func(t *testing.T) {
		req := &GetCorrectionScheduleListRequest{
			TypeIDList: []petition_entity.TypeID{9999},
		}
		assert.Equal(t, &apperrors.InvalidValue{Field: "Type"}, req.Validate())
	})

	t.Run("StartEndOfDay normalizes dates to 00:00:00 and 23:59:59", func(t *testing.T) {
		begin := time.Date(2024, time.May, 10, 14, 30, 15, 0, time.UTC)
		end := time.Date(2024, time.May, 15, 18, 45, 0, 0, time.UTC)

		req := &GetCorrectionScheduleListRequest{
			PetitionBeginAt: begin,
			PetitionEndAt:   end,
			ScheduleBeginAt: begin,
			ScheduleEndAt:   end,
		}

		req.StartEndOfDay()

		expectedBegin := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)
		expectedEnd := time.Date(2024, time.May, 15, 23, 59, 59, 0, time.UTC)

		assert.Equal(t, expectedBegin, req.PetitionBeginAt)
		assert.Equal(t, expectedEnd, req.PetitionEndAt)
		assert.Equal(t, expectedBegin, req.ScheduleBeginAt)
		assert.Equal(t, expectedEnd, req.ScheduleEndAt)
	})

	t.Run("SetRequiredFields sets default types when empty", func(t *testing.T) {
		req := &GetCorrectionScheduleListRequest{TypeIDList: nil}
		req.SetRequiredFields()
		assert.Equal(t, []int{petition_entity.TypeChangeSchedule, petition_entity.TypeSideSchedule}, req.TypeIDList)

		// Не перезаписывает, если список уже заполнен
		reqCustom := &GetCorrectionScheduleListRequest{TypeIDList: []int{petition_entity.TypeExchangeShift}}
		reqCustom.SetRequiredFields()
		assert.Equal(t, []int{petition_entity.TypeExchangeShift}, reqCustom.TypeIDList)
	})
}

func TestGetCorrectionScheduleRequest(t *testing.T) {
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	t.Run("Validate", func(t *testing.T) {
		assert.NoError(t, (&GetCorrectionScheduleRequest{ID: 1, User: user}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "id"}, (&GetCorrectionScheduleRequest{ID: 0, User: user}).Validate())
		assert.Equal(t, &apperrors.IsRequired{Field: "user"}, (&GetCorrectionScheduleRequest{ID: 1, User: nil}).Validate())
	})

	t.Run("VerifyUserAccess", func(t *testing.T) {
		tests := []struct {
			name    string
			req     *GetCorrectionScheduleRequest
			ownerID int
			wantErr error
		}{
			{
				name: "Owner has access even with RoleOp",
				req: &GetCorrectionScheduleRequest{
					User: &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				},
				ownerID: 10,
				wantErr: nil,
			},
			{
				name: "Management role (RoleAdmin) has access to foreign petition",
				req: &GetCorrectionScheduleRequest{
					User: &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleAdmin},
				},
				ownerID: 10,
				wantErr: nil,
			},
			{
				name: "Non-management foreign user is denied",
				req: &GetCorrectionScheduleRequest{
					User: &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleOp},
				},
				ownerID: 10,
				wantErr: &apperrors.AccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.req.VerifyUserAccess(tt.ownerID)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})
}

func TestGetCorrectionScheduleResponse_Permission(t *testing.T) {
	perm := NewGetCorrectionScheduleResponse_Permission()

	// Все переходы и действия изначально false
	for _, transitionID := range petition_models.TransitionIDList {
		assert.False(t, perm.Transitions[transitionID])
	}
	for _, actionID := range petition_models.ActionIDList {
		assert.False(t, perm.Actions[actionID])
	}

	// Установка флагов
	perm.SetTransition(petition_models.InProgress)
	perm.SetAction(petition_models.AddComment)

	assert.True(t, perm.Transitions[petition_models.InProgress])
	assert.True(t, perm.Actions[petition_models.AddComment])
}

func TestRemoveSchedulePlannedSnapshot(t *testing.T) {
	d1 := types.Date(time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC))
	d2 := types.Date(time.Date(2024, time.May, 2, 0, 0, 0, 0, time.UTC))
	d3 := types.Date(time.Date(2024, time.May, 3, 0, 0, 0, 0, time.UTC))

	planned := []*getCorrectionScheduleResponse_DayItem{
		{ID: 1, Date: &getCorrectionScheduleResponse_DateItem{Day: d1}},
		{ID: 2, Date: &getCorrectionScheduleResponse_DateItem{Day: d2}},
		{ID: 3, Date: &getCorrectionScheduleResponse_DateItem{Day: d3}},
	}

	filterDays := []*getCorrectionScheduleResponse_DayItem{
		{ID: 10, Date: &getCorrectionScheduleResponse_DateItem{Day: d1}},
		{ID: 30, Date: &getCorrectionScheduleResponse_DateItem{Day: d3}},
	}

	filtered := removeSchedulePlannedSnapshot(planned, filterDays)

	assert.Len(t, filtered, 2)
	assert.Equal(t, 1, filtered[0].ID)
	assert.Equal(t, 3, filtered[1].ID)

	// Пустой список фильтра возвращает пустой срез
	assert.Empty(t, removeSchedulePlannedSnapshot(planned, nil))
}

func TestGetCorrectionScheduleResponse_Intervals(t *testing.T) {
	t.Run("ShiftItem GetInterval", func(t *testing.T) {
		t1 := types.ShortTime(time.Date(1, 1, 1, 8, 30, 0, 0, time.UTC))
		t2 := types.ShortTime(time.Date(1, 1, 1, 17, 0, 0, 0, time.UTC))
		shift := &getCorrectionScheduleResponse_ShiftItem{
			TimeStart: t1,
			TimeEnd:   t2,
		}

		expected := time.Time(t1).Format(time_utils.ShortTimeLayout) + " — " + time.Time(t2).Format(time_utils.ShortTimeLayout)
		assert.Equal(t, expected, shift.GetInterval())
	})

	t.Run("DayItem GetInterval", func(t *testing.T) {
		testDate := types.Date(time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC))
		t1 := types.ShortTime(time.Date(1, 1, 1, 8, 0, 0, 0, time.UTC))
		t2 := types.ShortTime(time.Date(1, 1, 1, 12, 0, 0, 0, time.UTC))

		day := &getCorrectionScheduleResponse_DayItem{
			Date: &getCorrectionScheduleResponse_DateItem{Day: testDate},
			Shifts: []*getCorrectionScheduleResponse_ShiftItem{
				{TimeStart: t1, TimeEnd: t2},
			},
		}

		expected := "01.05.24 " + day.Shifts[0].GetInterval()
		assert.Equal(t, expected, day.GetInterval())
	})
}

func TestNewGetCorrectionScheduleResponse_TKViolation(t *testing.T) {
	violations := []*tk_template_service.Violation{
		{
			Code:     tk_template_service.ViolationCodeShiftDuration,
			IsCancel: true, // Должен попасть в результат
		},
		{
			Code:     tk_template_service.ViolationCodeHoursPerWeek,
			IsCancel: false, // Не должен попасть
		},
	}

	result := newGetCorrectionScheduleResponse_TKViolation(violations)

	assert.Len(t, result, 1)
	assert.Equal(t, tk_template_service.ViolationCodeShiftDuration, result[0].Code)
}
