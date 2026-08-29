package petition_correction_schedule_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

// 1. Шаблон перехода без ивента
func TestUseCase_Transitions_InProgress(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 0, // Невалидный ID
			User:       user,
		}

		err := tc.InProgress(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_GetCorrectionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(nil, errors.New("not found"))

		err := tc.InProgress(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_TransitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(errors.New("transition denied"))

		err := tc.InProgress(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.InProgress(ctx, req)
		assert.NoError(t, err)
	})
}

// 2. Шаблон перехода с отправкой ивента через dispatcher
func TestUseCase_Transitions_Decline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{
		PetitionID: 1,
		User:       user,
	}

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().
		GetCorrectionSchedule(ctx, req.PetitionID).
		Return(correction, nil)

	tc.petitionUCMock.EXPECT().
		Transition(ctx, correction, gomock.Any()).
		Return(nil)

	// Проверяем вызов диспатчера ивентов
	tc.dispatcherMock.EXPECT().
		Ring(gomock.Any(), gomock.Any()).
		Return(nil)

	tc.auditMock.EXPECT().
		Create(ctx, gomock.Any()).
		Return(nil)

	err := tc.Decline(ctx, req)
	assert.NoError(t, err)
}

// 3. Специфичный переход с проверкой и назначением согласующих (RG)
func TestUseCase_WaitBossApprove(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Success_NoRgFound_ReturnsEarly", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		// Заявка без планового снапшота -> GetRgIDList() вернет nil/empty
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		// При отсутствии руководителей метод безопасно завершается nil без вызова Transition
		err := tc.WaitBossApprove(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Success_RgFound_AddsApproverAndTransitions", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		rgRole := project_entity.ProjectEmployeeRole{
			Role:     employee_entity.RoleRg,
			Employee: employee_entity.Employee{ID: 50},
		}

		petition := &petition_entity.Petition{
			ID: 1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_PLANNED_SHAPSHOT,
					Project: &project_entity.Project{
						EmployeeRoles: []project_entity.ProjectEmployeeRole{rgRole},
					},
				},
			},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		approverEmp := employee_entity.Employee{ID: 50, Fio: "Руководитель Р.Р."}
		tc.employeeRepoMock.EXPECT().
			Get(ctx, 50).
			Return(approverEmp, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.WaitBossApprove(ctx, req)
		assert.NoError(t, err)

		// Проверяем добавление согласующего и фиксацию изменения в заявке
		assert.Len(t, petition.Approvers, 1)
		assert.Equal(t, 50, petition.Approvers[0].ID)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyApprovers, petition.Changes[0].PropertyID)
	})

	t.Run("Error_EmployeeRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		rgRole := project_entity.ProjectEmployeeRole{
			Role:     employee_entity.RoleRg,
			Employee: employee_entity.Employee{ID: 50},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				ID: 1,
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{
						Type: schedule_entity.TYPE_PLANNED_SHAPSHOT,
						Project: &project_entity.Project{
							EmployeeRoles: []project_entity.ProjectEmployeeRole{rgRole},
						},
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, 50).
			Return(employee_entity.Employee{}, errors.New("employee not found"))

		err := tc.WaitBossApprove(ctx, req)
		assert.Error(t, err)
	})
}

// 4. Финальный переход Approve с транзакцией и ветками типов заявок
func TestUseCase_Approve(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleAdmin}

	validReq := &petition_dto.TransitionRequest{
		PetitionID: 1,
		User:       user,
	}

	t.Run("Error_TransitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{ID: 1},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, validReq.PetitionID).
			Return(correction, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(errors.New("cannot approve"))

		err := tc.Approve(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Success_TypeChangeSchedule", func(t *testing.T) {
		tc := newTestUseCase(t)

		changeDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeDayOffID,
		}

		changeShift := &schedule_entity.ScheduleShift{
			Type:    schedule_entity.TYPE_CHANGE,
			BeginAt: date,
			EndAt:   date,
			Days:    []*schedule_entity.ScheduleShiftDay{changeDay},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			OperatorID: 10,
			Petition: &petition_entity.Petition{
				ID:             1,
				TypeID:         petition_entity.TypeChangeSchedule,
				ScheduleShifts: []*schedule_entity.ScheduleShift{changeShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, validReq.PetitionID).
			Return(correction, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(nil)

		// Дни текущего графика работы
		realDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeWorkID,
			Shift:     &schedule_entity.ScheduleShift{ProjectID: 1},
		}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, correction.OperatorID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{realDay}, nil)

		tc.shiftDayRepoMock.EXPECT().
			Store(ctx, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.Approve(ctx, validReq)
		assert.NoError(t, err)
	})

	t.Run("Success_TypeSideSchedule", func(t *testing.T) {
		tc := newTestUseCase(t)

		sideDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{
				{Begin: 96, End: 143},
			},
		}

		sideShift := &schedule_entity.ScheduleShift{
			Type:    schedule_entity.TYPE_SIDE,
			BeginAt: date,
			EndAt:   date,
			Days:    []*schedule_entity.ScheduleShiftDay{sideDay},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 2,
			OperatorID: 10,
			Petition: &petition_entity.Petition{
				ID:             2,
				TypeID:         petition_entity.TypeSideSchedule,
				ScheduleShifts: []*schedule_entity.ScheduleShift{sideShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, validReq.PetitionID).
			Return(correction, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, correction, gomock.Any()).
			Return(nil)

		realDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeDayOffID,
			DayType:   &schedule_entity.ScheduleDayType{ID: schedule_entity.DayTypeDayOffID},
			Shift:     &schedule_entity.ScheduleShift{ProjectID: 1},
		}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, correction.OperatorID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{realDay}, nil)

		tc.shiftDayRepoMock.EXPECT().
			Store(ctx, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.Approve(ctx, validReq)
		assert.NoError(t, err)
	})
}

func TestUseCase_Transitions_ReturnInProgress(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.ReturnInProgress(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_Delay(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.Delay(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_Cancel(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.Cancel(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_SchedulerDecline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.SchedulerDecline(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_WaitFeedback(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.WaitFeedback(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_ProvideFeedback(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.ProvideFeedback(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_BossApprove(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.BossApprove(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_BossDecline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.PetitionID).Return(correction, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, correction, gomock.Any()).Return(nil)
	tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.BossDecline(ctx, req)
	assert.NoError(t, err)
}
