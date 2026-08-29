package petition_exchange_shift_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	domain "github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	petition_exchange_shift_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/exchange_shift/mocks"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"go.uber.org/mock/gomock"
)

type testUseCase struct {
	*UseCase
	ctrl                *gomock.Controller
	petitionRepoMock    *petition_exchange_shift_mocks.MockiPetitionRepo
	shiftRepoMock       *petition_exchange_shift_mocks.MockiShiftRepo
	shiftDayRepoMock    *petition_exchange_shift_mocks.MockiShiftDayRepo
	employeeRepoMock    *petition_exchange_shift_mocks.MockiEmployeeRepo
	projectLinkRepoMock *petition_exchange_shift_mocks.MockiProjectLinkRepo
	petitionUCMock      *petition_exchange_shift_mocks.MockiPetitionUC
	trmMock             *domain.MockTransactionManager
	auditMock           *domain.MockAudit
	dispatcherMock      *domain.MockDispatcher
	loggerMock          *domain.MockLogger
}

func newTestUseCase(t *testing.T) *testUseCase {
	ctrl := gomock.NewController(t)
	petitionRepoMock := petition_exchange_shift_mocks.NewMockiPetitionRepo(ctrl)
	shiftRepoMock := petition_exchange_shift_mocks.NewMockiShiftRepo(ctrl)
	shiftDayRepoMock := petition_exchange_shift_mocks.NewMockiShiftDayRepo(ctrl)
	employeeRepoMock := petition_exchange_shift_mocks.NewMockiEmployeeRepo(ctrl)
	projectLinkRepoMock := petition_exchange_shift_mocks.NewMockiProjectLinkRepo(ctrl)
	petitionUCMock := petition_exchange_shift_mocks.NewMockiPetitionUC(ctrl)
	trmMock := domain.NewMockTransactionManager(ctrl)
	auditMock := domain.NewMockAudit(ctrl)
	dispatcherMock := domain.NewMockDispatcher(ctrl)
	loggerMock := domain.NewMockLogger(ctrl)

	uc := New(
		petitionRepoMock,
		shiftRepoMock,
		shiftDayRepoMock,
		employeeRepoMock,
		projectLinkRepoMock,
		petitionUCMock,
		trmMock,
		auditMock,
		dispatcherMock,
		loggerMock,
		"https://wfm.example.com",
	)

	return &testUseCase{
		UseCase:             uc,
		ctrl:                ctrl,
		petitionRepoMock:    petitionRepoMock,
		shiftRepoMock:       shiftRepoMock,
		shiftDayRepoMock:    shiftDayRepoMock,
		employeeRepoMock:    employeeRepoMock,
		projectLinkRepoMock: projectLinkRepoMock,
		petitionUCMock:      petitionUCMock,
		trmMock:             trmMock,
		auditMock:           auditMock,
		dispatcherMock:      dispatcherMock,
		loggerMock:          loggerMock,
	}
}

func TestUseCase_GetExchangeInfo(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExchangeShiftInfoRequest{
			EmployeeID: 0,
			Date:       date,
		}

		res, err := tc.GetExchangeInfo(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Error_ShiftDayRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExchangeShiftInfoRequest{
			EmployeeID: 10,
			Date:       date,
		}

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, req.Date).
			Return(schedule_entity.ScheduleShiftDay{}, errors.New("db error"))

		res, err := tc.GetExchangeInfo(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExchangeShiftInfoRequest{
			EmployeeID: 10,
			Date:       date,
		}

		day := schedule_entity.ScheduleShiftDay{
			ID:  1,
			Day: date,
		}

		emp := employee_entity.Employee{ID: 10}

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, req.Date).
			Return(day, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, req.EmployeeID).
			Return(emp, nil)

		epShift := &schedule_entity.ScheduleShift{
			EmployeeID: 10,
			BeginAt:    date,
			EndAt:      date,
		}
		ep := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			StatusID:      petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: epShift,
		}
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           100,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{ep},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeByPeriod(ctx, gomock.Any(), gomock.Any(), req.EmployeeID, gomock.Any()).
			Return([]*petition_exchange_shift_entity.PetitionExchangeShift{exchange}, nil).
			Times(2)

		res, err := tc.GetExchangeInfo(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ScheduleShiftDayID)
		assert.NotEmpty(t, res.PetitionExistUrl)
	})
}

func TestUseCase_CreateExchangeShift(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	validReq := &petition_exchange_shift_dto.CreateExchangeShiftRequest{
		EmployeeID:  10,
		Comment:     "Хочу обменяться",
		User:        user,
		ExchangeDay: &petition_models.DayItem{ID: 1, Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID},
	}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.CreateExchangeShiftRequest{
			EmployeeID: 0,
		}

		res, err := tc.CreateExchangeShift(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Error_ShiftDayRepoGetFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, validReq.ExchangeDay.ID).
			Return(schedule_entity.ScheduleShiftDay{}, errors.New("day not found"))

		res, err := tc.CreateExchangeShift(ctx, validReq)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		day := schedule_entity.ScheduleShiftDay{
			ID: 1,
			Shift: &schedule_entity.ScheduleShift{
				ProjectSchemeID: 5,
				ProjectID:       1,
			},
		}

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, validReq.ExchangeDay.ID).
			Return(day, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		storedShift := &schedule_entity.ScheduleShift{ID: 100}
		tc.shiftRepoMock.EXPECT().StorePetitionV2(ctx, gomock.Any()).Return(storedShift, nil)

		tc.petitionRepoMock.EXPECT().
			CreatePetition(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, p *petition_entity.Petition) error {
				p.ID = 42
				return nil
			})

		tc.petitionRepoMock.EXPECT().CreatePetitionScheduleShift(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateExchangeShift(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateComment(ctx, gomock.Any()).Return(nil)

		authorShift := &schedule_entity.ScheduleShift{
			BeginAt: date,
			EndAt:   date,
		}

		createdExchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID:         1,
			PetitionID: 42,
			Operator:   &employee_entity.Employee{Fio: "Оператор О.О."},
			Petition: &petition_entity.Petition{
				ID:             42,
				AuthorID:       10,
				Type:           &petition_entity.PetitionType{Title: "Обмен сменами"},
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, 42).
			Return(createdExchange, nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		res, err := tc.CreateExchangeShift(ctx, validReq)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 42, res.ID)
	})
}

func TestUseCase_GetExistPetition(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExistPetitionRequest{ScheduleShiftDayID: 0}

		res, err := tc.GetExistPetition(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExistPetitionRequest{
			ScheduleShiftDayID: 1,
			EmployeeID:         10,
		}

		day := schedule_entity.ScheduleShiftDay{
			ID:  1,
			Day: date,
		}

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, req.ScheduleShiftDayID).
			Return(day, nil)

		tc.petitionRepoMock.EXPECT().
			GetExchangeByPeriod(ctx, gomock.Any(), gomock.Any(), req.EmployeeID, gomock.Any()).
			Return(nil, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, req.EmployeeID).
			Return(employee_entity.Employee{ID: 10}, nil)

		res, err := tc.GetExistPetition(ctx, req)
		assert.NoError(t, err)
		assert.Nil(t, res)
	})
}

func TestUseCase_GetExchangeShiftList(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExchangeShiftListRequest{
			StatusIDList: []petition_entity.StatusID{petition_entity.StatusInProgress},
		}

		res, err := tc.GetExchangeShiftList(ctx, req, nil)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_exchange_shift_dto.GetExchangeShiftListRequest{}

		shift := &schedule_entity.ScheduleShift{
			Project: &project_entity.Project{Title: "Проект"},
			Days:    []*schedule_entity.ScheduleShiftDay{{Day: time.Now()}},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			Operator: &employee_entity.Employee{
				Location: employee_entity.EmployeeLocation{Title: "Москва"},
			},
			Petition: &petition_entity.Petition{
				ID:             1,
				Author:         &employee_entity.Employee{Fio: "Автор"},
				Status:         &petition_entity.PetitionStatus{ID: 1, Title: "Ожидает"},
				ScheduleShifts: []*schedule_entity.ScheduleShift{shift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShiftList(ctx, req, nil).
			Return([]*petition_exchange_shift_entity.PetitionExchangeShift{exchange}, nil)

		res, err := tc.GetExchangeShiftList(ctx, req, nil)
		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.Equal(t, "Проект", res[0].Project)
	})
}

func TestUseCase_GetExchangeShift(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_AccessDenied", func(t *testing.T) {
		tc := newTestUseCase(t)

		foreignUser := &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleOp}
		req := &petition_exchange_shift_dto.GetExchangeShiftRequest{
			ID:   1,
			User: foreignUser,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			OperatorID: 10,
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{ProjectID: 100},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.ID).
			Return(exchange, nil)

		res, err := tc.GetExchangeShift(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
		ownerUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
		req := &petition_exchange_shift_dto.GetExchangeShiftRequest{
			ID:   1,
			User: ownerUser,
		}

		authorDay := &schedule_entity.ScheduleShiftDay{Day: date}
		authorShift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
			Project:   &project_entity.Project{ID: 1, Title: "Проект"},
			Days:      []*schedule_entity.ScheduleShiftDay{authorDay},
		}

		authorEmp := &employee_entity.Employee{
			ID:       10,
			Fio:      "Автор",
			Fte:      "1.0",
			Location: employee_entity.EmployeeLocation{Title: "Москва"},
			Post:     employee_entity.EmployeePost{Title: "Оператор"},
		}

		participantDay := &schedule_entity.ScheduleShiftDay{Day: date}
		participantEmp := &employee_entity.Employee{
			ID:       20,
			Fio:      "Откликнувшийся",
			Fte:      "1.0",
			Location: employee_entity.EmployeeLocation{Title: "Тверь"},
			Post:     employee_entity.EmployeePost{Title: "Оператор"},
		}
		participantShift := &schedule_entity.ScheduleShift{
			EmployeeID: 20,
			Employee:   participantEmp,
			ProjectID:  1,
			Project:    &project_entity.Project{ID: 1, Title: "Проект"},
			Days:       []*schedule_entity.ScheduleShiftDay{participantDay},
		}
		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
			ScheduleShift: participantShift,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID:                   1,
			OperatorID:           10,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition: &petition_entity.Petition{
				ID:             1,
				AuthorID:       10,
				Author:         authorEmp,
				Type:           &petition_entity.PetitionType{ID: 3, Title: "Обмен сменами"},
				StatusID:       petition_entity.StatusWaitingBossApprove,
				Status:         &petition_entity.PetitionStatus{ID: 6, Title: "Ждет согласования"},
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().GetExchangeShift(ctx, req.ID).Return(exchange, nil)

		tc.projectLinkRepoMock.EXPECT().
			GetLinks(ctx, 1).
			Return(nil, nil)

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, 10, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, 20, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		res, err := tc.GetExchangeShift(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Автор", res.Author.FIO)
		assert.Len(t, res.ParticipantsShiftExchange, 1)
	})
}

func TestGetExchangeLimit(t *testing.T) {
	dateMay := time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)
	limitVal := 10

	t.Run("Success_IndividualLimit", func(t *testing.T) {
		emp := employee_entity.Employee{
			ID: 10,
			LimitExchange: []*employee_entity.EmployeeLimitExchange{
				{Month: 5, Value: &limitVal},
			},
		}

		day := &schedule_entity.ScheduleShiftDay{
			Day: dateMay,
		}

		exchangeShifts := []*petition_exchange_shift_entity.PetitionExchangeShift{
			{}, {},
		}

		limit, reservedLimit := getExchangeLimit(exchangeShifts, emp, day)

		assert.NotNil(t, limit)
		assert.NotNil(t, reservedLimit)
		assert.Equal(t, 10, *limit)
		assert.Equal(t, 8, *reservedLimit)
	})

	t.Run("Success_ProjectLimit_CalculatesReservedPetitions", func(t *testing.T) {
		emp := employee_entity.Employee{
			ID:            10,
			LimitExchange: nil,
		}

		proj := &project_entity.Project{
			ID: 1,
			ProjectLimitExchanges: []*project_entity.ProjectLimitExchange{
				{Month: 5, Value: &limitVal},
			},
		}

		shift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
			Project:   proj,
		}

		day := &schedule_entity.ScheduleShiftDay{
			Day:   dateMay,
			Shift: shift,
		}

		authorShift := &schedule_entity.ScheduleShift{
			EmployeeID: 10,
			ProjectID:  1,
		}
		petitionAuthor := &petition_exchange_shift_entity.PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		partShift := &schedule_entity.ScheduleShift{
			EmployeeID: 10,
			ProjectID:  1,
		}
		part := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ScheduleShift: partShift,
		}
		petitionPart := &petition_exchange_shift_entity.PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{{}},
			},
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{part},
		}

		exchangeShifts := []*petition_exchange_shift_entity.PetitionExchangeShift{
			petitionAuthor,
			petitionPart,
		}

		limit, reservedLimit := getExchangeLimit(exchangeShifts, emp, day)

		assert.NotNil(t, limit)
		assert.NotNil(t, reservedLimit)
		assert.Equal(t, 10, *limit)
		assert.Equal(t, 8, *reservedLimit)
	})

	t.Run("Success_NoLimits_ReturnsNil", func(t *testing.T) {
		emp := employee_entity.Employee{
			ID:            10,
			LimitExchange: nil,
		}

		day := &schedule_entity.ScheduleShiftDay{
			Day:   dateMay,
			Shift: nil,
		}

		limit, reservedLimit := getExchangeLimit(nil, emp, day)

		assert.Nil(t, limit)
		assert.Nil(t, reservedLimit)
	})
}
