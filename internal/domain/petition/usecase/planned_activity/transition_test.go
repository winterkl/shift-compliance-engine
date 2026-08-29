package petition_planned_activity_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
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
			PetitionID: 0, // Ошибка валидации
			User:       user,
		}

		err := tc.InProgress(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_GetPlannedActivityFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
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

		pa := &entity.PetitionPlannedActivity{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, pa, gomock.Any()).
			Return(errors.New("cannot transit"))

		err := tc.InProgress(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		pa := &entity.PetitionPlannedActivity{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, pa, gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.InProgress(ctx, req)
		assert.NoError(t, err)
	})
}

// 2. Шаблон перехода с диспатчером ивентов
func TestUseCase_Transitions_WaitFeedback(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{
		PetitionID: 1,
		User:       user,
	}

	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().
		GetPlannedActivity(ctx, req.PetitionID).
		Return(pa, nil)

	tc.petitionUCMock.EXPECT().
		Transition(ctx, pa, gomock.Any()).
		Return(nil)

	// Проверяем вызов диспатчера
	tc.dispatcherMock.EXPECT().
		Ring(gomock.Any(), gomock.Any()).
		Return(nil)

	tc.auditMock.EXPECT().
		Create(ctx, gomock.Any()).
		Return(nil)

	err := tc.WaitFeedback(ctx, req)
	assert.NoError(t, err)
}

// 3. Специфичный переход WaitBossApprove со списком согласующих
func TestUseCase_WaitBossApprove(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Error_EmployeeRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID:      1,
			RecipientIDList: []int{50},
			User:            user,
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{ID: 1},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, 50).
			Return(employee_entity.Employee{}, errors.New("employee not found"))

		err := tc.WaitBossApprove(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID:      1,
			RecipientIDList: []int{50},
			User:            user,
		}

		petition := &petition_entity.Petition{ID: 1}
		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		approver := employee_entity.Employee{ID: 50, Fio: "Руководитель Р.Р."}
		tc.employeeRepoMock.EXPECT().
			Get(ctx, 50).
			Return(approver, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, pa, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.WaitBossApprove(ctx, req)
		assert.NoError(t, err)

		// Проверяем добавление согласующего и изменения в заявке
		assert.Len(t, petition.Approvers, 1)
		assert.Equal(t, 50, petition.Approvers[0].ID)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyApprovers, petition.Changes[0].PropertyID)
		assert.Equal(t, "Руководитель Р.Р.", petition.Changes[0].ValueTo)
	})
}

// 4. Переход Approve со вложенной транзакцией и сохранением событий в wsRepo
func TestUseCase_Approve(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleAdmin}

	validReq := &petition_dto.TransitionRequest{
		PetitionID: 1,
		User:       user,
	}

	t.Run("Error_TransitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{ID: 1},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, validReq.PetitionID).
			Return(pa, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, pa, gomock.Any()).
			Return(errors.New("cannot approve"))

		err := tc.Approve(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Success_WithEventsAndDeletions", func(t *testing.T) {
		tc := newTestUseCase(t)

		futureDay := time.Now().UTC().Add(48 * time.Hour).Truncate(24 * time.Hour)
		eventDate := futureDay.Add(8 * time.Hour)

		trainingType := &schedule_entity.ScheduleEventType{
			ID:    schedule_entity.TrainingEventTypeID,
			Title: "Обучение",
		}

		// Событие активности с одним сотрудником
		emp := &employee_entity.Employee{ID: 20, Fio: "Сотрудник"}
		paEvent := &entity.PetitionPlannedActivityEvent{
			ID:          100,
			Begin:       eventDate,
			End:         eventDate.Add(2 * time.Hour),
			EventTypeID: trainingType.ID,
			EventType:   trainingType,
			Employees:   []*employee_entity.Employee{emp},
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID:            1,
			Petition:              &petition_entity.Petition{ID: 1, StatusID: petition_entity.StatusInProgress},
			PlannedActivityEvents: []*entity.PetitionPlannedActivityEvent{paEvent},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, validReq.PetitionID).
			Return(pa, nil)

		// trm.Do вызывается дважды (внешний в Approve и внутренний в approvePlannedActivity)
		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			}).
			Times(2)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, pa, gomock.Any()).
			Return(nil)

		// Реальная рабочая смена для сотрудника
		realDay := &schedule_entity.ScheduleShiftDay{
			Day: futureDay,
			Shift: &schedule_entity.ScheduleShift{
				Project: &project_entity.Project{ID: 1},
			},
		}
		ws := &schedule_entity.ScheduleWorkShift{
			ID:    1,
			Day:   realDay, // Связываем с днем
			Begin: 80,
			End:   200,
		}

		// Стороннее событие, которое будет удалено
		otherEvent := &schedule_entity.ScheduleShiftDayEvent{
			ID:        77,
			Begin:     100,
			End:       115,
			WorkShift: ws,
			EventType: &schedule_entity.ScheduleEventType{ID: schedule_entity.CoachingEventTypeID, Title: "Коучинг"},
		}
		ws.Events = []*schedule_entity.ScheduleShiftDayEvent{otherEvent}
		realDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, emp.ID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{realDay}, nil)

		// Проверяем вставку нового события и удаление конфликтующего
		tc.wsRepoMock.EXPECT().
			InsertEvents(ctx, gomock.Any()).
			Return(nil)

		tc.wsRepoMock.EXPECT().
			DeleteEvents(ctx, []int{77}).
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
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.ReturnInProgress(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_Delay(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.Delay(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_Cancel(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.Cancel(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_Decline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.Decline(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_ProvideFeedback(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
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
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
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
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.BossDecline(ctx, req)
	assert.NoError(t, err)
}

func TestUseCase_Transitions_SchedulerDecline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}
	tc := newTestUseCase(t)

	req := &petition_dto.TransitionRequest{PetitionID: 1, User: user}
	pa := &entity.PetitionPlannedActivity{PetitionID: 1}

	tc.petitionRepoMock.EXPECT().GetPlannedActivity(ctx, req.PetitionID).Return(pa, nil)
	tc.petitionUCMock.EXPECT().Transition(ctx, pa, gomock.Any()).Return(nil)
	tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := tc.SchedulerDecline(ctx, req)
	assert.NoError(t, err)
}
