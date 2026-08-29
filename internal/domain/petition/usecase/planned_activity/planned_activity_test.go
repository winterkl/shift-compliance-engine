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
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	petition_planned_activity_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/planned_activity/mocks"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"go.uber.org/mock/gomock"
)

type testUseCase struct {
	*UseCase
	ctrl             *gomock.Controller
	petitionRepoMock *petition_planned_activity_mocks.MockiPetitionRepo
	shiftDayRepoMock *petition_planned_activity_mocks.MockiShiftDayRepo
	employeeRepoMock *petition_planned_activity_mocks.MockiEmployeeRepo
	wsRepoMock       *petition_planned_activity_mocks.MockiWorkShiftRepo
	petitionUCMock   *petition_planned_activity_mocks.MockiPetitionUC
	trmMock          *domain.MockTransactionManager
	auditMock        *domain.MockAudit
	dispatcherMock   *domain.MockDispatcher
	loggerMock       *domain.MockLogger
}

func newTestUseCase(t *testing.T) *testUseCase {
	ctrl := gomock.NewController(t)
	petitionRepoMock := petition_planned_activity_mocks.NewMockiPetitionRepo(ctrl)
	shiftDayRepoMock := petition_planned_activity_mocks.NewMockiShiftDayRepo(ctrl)
	employeeRepoMock := petition_planned_activity_mocks.NewMockiEmployeeRepo(ctrl)
	wsRepoMock := petition_planned_activity_mocks.NewMockiWorkShiftRepo(ctrl)
	petitionUCMock := petition_planned_activity_mocks.NewMockiPetitionUC(ctrl)
	trmMock := domain.NewMockTransactionManager(ctrl)
	auditMock := domain.NewMockAudit(ctrl)
	dispatcherMock := domain.NewMockDispatcher(ctrl)
	loggerMock := domain.NewMockLogger(ctrl)

	uc := New(
		petitionRepoMock,
		shiftDayRepoMock,
		employeeRepoMock,
		wsRepoMock,
		petitionUCMock,
		trmMock,
		auditMock,
		dispatcherMock,
		loggerMock,
		"https://wfm.example.com",
	)

	return &testUseCase{
		UseCase:          uc,
		ctrl:             ctrl,
		petitionRepoMock: petitionRepoMock,
		shiftDayRepoMock: shiftDayRepoMock,
		employeeRepoMock: employeeRepoMock,
		wsRepoMock:       wsRepoMock,
		petitionUCMock:   petitionUCMock,
		trmMock:          trmMock,
		auditMock:        auditMock,
		dispatcherMock:   dispatcherMock,
		loggerMock:       loggerMock,
	}
}

func TestUseCase_CheckEmployeeScheme(t *testing.T) {
	ctx := context.Background()
	day := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CheckEmployeeSchemeRequest{EmployeeIDList: nil} // Пустой список сотрудников

		res, err := tc.CheckEmployeeScheme(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Error_ShiftDayRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CheckEmployeeSchemeRequest{
			EmployeeIDList: []int{10},
			Begin:          day.Add(9 * time.Hour),
			End:            day.Add(10 * time.Hour),
		}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperators(ctx, []int{10}, gomock.Any(), gomock.Any(), schedule_entity.TYPE_REAL).
			Return(nil, errors.New("db error"))

		res, err := tc.CheckEmployeeScheme(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success_AllEmptySchedule_ReturnsEmptyScheduleWarning", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CheckEmployeeSchemeRequest{
			EmployeeIDList: []int{10},
			Begin:          day.Add(9 * time.Hour),
			End:            day.Add(10 * time.Hour),
		}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperators(ctx, []int{10}, gomock.Any(), gomock.Any(), schedule_entity.TYPE_REAL).
			Return(nil, nil)

		res, err := tc.CheckEmployeeScheme(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Len(t, res.Items, 1)
		assert.Equal(t, dto.MessageEmptySchedule, res.Items[0].WarningMessage)
	})

	t.Run("Success_FullPipelineWithoutWarnings", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CheckEmployeeSchemeRequest{
			EmployeeIDList: []int{10},
			Begin:          day.Add(10 * time.Hour), // slot 120
			End:            day.Add(11 * time.Hour), // slot 132 - 1 = 131
		}

		// 1. Реальная смена найдена
		ws := &schedule_entity.ScheduleWorkShift{
			Begin: 96,  // 08:00
			End:   200, // 16:40 (покрывает [120, 131])
		}
		shiftDay := schedule_entity.ScheduleShiftDay{
			Day:        day,
			DayTypeID:  schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{ws},
			Shift:      &schedule_entity.ScheduleShift{EmployeeID: 10},
		}
		ws.Day = &shiftDay

		tc.shiftDayRepoMock.EXPECT().
			FindByOperators(ctx, []int{10}, gomock.Any(), gomock.Any(), schedule_entity.TYPE_REAL).
			Return([]schedule_entity.ScheduleShiftDay{shiftDay}, nil)

		// 3. checkEmpWorkShift
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, 10, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{&shiftDay}, nil)

		// 4. checkEventExist
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, 10, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{&shiftDay}, nil)

		res, err := tc.CheckEmployeeScheme(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Len(t, res.Items, 1)
		assert.Equal(t, dto.MessageEventExist, res.Items[0].WarningMessage)
		assert.Empty(t, res.Items[0].Info) // Фактических пересечений с другими событиями нет
	})
}

func TestUseCase_CreatePlannedActivity(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 100}
	day := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	validItem := &dto.CreatePlannedActivityRequest_Item{
		Begin:       types.DateTime(day.Add(10 * time.Hour)),
		End:         types.DateTime(day.Add(11 * time.Hour)),
		EventTypeID: 1,
	}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CreatePlannedActivityRequest{EmployeeIDList: nil}

		id, err := tc.CreatePlannedActivity(ctx, req)
		assert.Error(t, err)
		assert.Equal(t, 0, id)
	})

	t.Run("Error_TransactionFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CreatePlannedActivityRequest{
			EmployeeIDList: []int{10},
			Items:          []*dto.CreatePlannedActivityRequest_Item{validItem},
			User:           user,
		}

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			Return(errors.New("transaction error"))

		id, err := tc.CreatePlannedActivity(ctx, req)
		assert.Error(t, err)
		assert.Equal(t, 0, id)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.CreatePlannedActivityRequest{
			EmployeeIDList: []int{10},
			Items:          []*dto.CreatePlannedActivityRequest_Item{validItem},
			User:           user,
		}

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().
			CreatePetition(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, p *petition_entity.Petition) error {
				p.ID = 42
				return nil
			})

		tc.petitionRepoMock.EXPECT().
			CreatePlannedActivity(ctx, gomock.Any()).
			Return(nil)

		id, err := tc.CreatePlannedActivity(ctx, req)
		assert.NoError(t, err)
		assert.Equal(t, 42, id)
	})
}

func TestUseCase_GetPlannedActivityList(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.GetPlannedActivityListRequest{}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivityList(ctx, req, nil).
			Return(nil, errors.New("db error"))

		res, err := tc.GetPlannedActivityList(ctx, req, nil)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.GetPlannedActivityListRequest{}

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:     1,
				Status: &petition_entity.PetitionStatus{Title: "В работе"},
				Author: &employee_entity.Employee{Fio: "Автор"},
			},
			PlannedActivityEvents: []*entity.PetitionPlannedActivityEvent{
				{
					Begin:     time.Date(2024, time.May, 5, 0, 0, 0, 0, time.UTC),
					EventType: &schedule_entity.ScheduleEventType{Title: "Обучение"},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivityList(ctx, req, nil).
			Return([]*entity.PetitionPlannedActivity{pa}, nil)

		res, err := tc.GetPlannedActivityList(ctx, req, nil)
		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 1, res[0].PetitionID)
	})
}

func TestUseCase_GetPlannedActivity(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleAdmin}
	req := &dto.GetPlannedActivityRequest{PetitionID: 1, User: user}

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(nil, errors.New("not found"))

		res, err := tc.GetPlannedActivity(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		date := time.Date(2024, time.May, 10, 10, 0, 0, 0, time.UTC)

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:       1,
				StatusID: petition_entity.StatusInProgress,
				Status:   &petition_entity.PetitionStatus{Title: "В работе"},
				Type:     &petition_entity.PetitionType{Title: "Плановая активность"},
				Author: &employee_entity.Employee{
					Fio:  "Автор",
					Post: employee_entity.EmployeePost{Title: "Тимлид"},
				},
			},
			PlannedActivityEvents: []*entity.PetitionPlannedActivityEvent{
				{
					ID:        100,
					Begin:     date,
					End:       date.Add(2 * time.Hour),
					EventType: &schedule_entity.ScheduleEventType{Title: "Обучение"},
					Employees: []*employee_entity.Employee{
						{ID: 20, Fio: "Сотрудник"},
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, 20, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		res, err := tc.GetPlannedActivity(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Автор", res.Author)
	})
}

func TestUseCase_DeletePlannedActivity(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.DeletePlannedActivityRequest{EventID: 1, EmployeeID: 10}

		tc.petitionRepoMock.EXPECT().
			DeletePlannedActivityEmployee(ctx, req).
			Return(errors.New("db delete error"))

		err := tc.DeletePlannedActivity(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &dto.DeletePlannedActivityRequest{EventID: 1, EmployeeID: 10}

		tc.petitionRepoMock.EXPECT().
			DeletePlannedActivityEmployee(ctx, req).
			Return(nil)

		err := tc.DeletePlannedActivity(ctx, req)
		assert.NoError(t, err)
	})
}
