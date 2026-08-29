package petition_correction_schedule_usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_change_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	petition_correction_schedule_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/correction_schedule/mocks"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"go.uber.org/mock/gomock"
)

type testUseCase struct {
	*UseCase
	ctrl             *gomock.Controller
	petitionRepoMock *petition_correction_schedule_mocks.MockiPetitionRepo
	shiftRepoMock    *petition_correction_schedule_mocks.MockiShiftRepo
	shiftDayRepoMock *petition_correction_schedule_mocks.MockiShiftDayRepo
	employeeRepoMock *petition_correction_schedule_mocks.MockiEmployeeRepo
	petitionUCMock   *petition_correction_schedule_mocks.MockiPetitionUC
	trmMock          *domain.MockTransactionManager
	auditMock        *domain.MockAudit
	dispatcherMock   *domain.MockDispatcher
	tkTemplateMock   *petition_correction_schedule_mocks.MockiTKTemplateService
	loggerMock       *domain.MockLogger
}

func newTestUseCase(t *testing.T) *testUseCase {
	ctrl := gomock.NewController(t)
	petitionRepoMock := petition_correction_schedule_mocks.NewMockiPetitionRepo(ctrl)
	shiftRepoMock := petition_correction_schedule_mocks.NewMockiShiftRepo(ctrl)
	shiftDayRepoMock := petition_correction_schedule_mocks.NewMockiShiftDayRepo(ctrl)
	employeeRepoMock := petition_correction_schedule_mocks.NewMockiEmployeeRepo(ctrl)
	petitionUCMock := petition_correction_schedule_mocks.NewMockiPetitionUC(ctrl)
	trmMock := domain.NewMockTransactionManager(ctrl)
	auditMock := domain.NewMockAudit(ctrl)
	dispatcherMock := domain.NewMockDispatcher(ctrl)
	tkTemplateMock := petition_correction_schedule_mocks.NewMockiTKTemplateService(ctrl)
	loggerMock := domain.NewMockLogger(ctrl)

	uc := New(
		petitionRepoMock,
		shiftRepoMock,
		shiftDayRepoMock,
		employeeRepoMock,
		petitionUCMock,
		trmMock,
		auditMock,
		dispatcherMock,
		tkTemplateMock,
		loggerMock,
		"https://wfm.example.com",
	)

	return &testUseCase{
		UseCase:          uc,
		ctrl:             ctrl,
		petitionRepoMock: petitionRepoMock,
		shiftRepoMock:    shiftRepoMock,
		shiftDayRepoMock: shiftDayRepoMock,
		employeeRepoMock: employeeRepoMock,
		petitionUCMock:   petitionUCMock,
		trmMock:          trmMock,
		auditMock:        auditMock,
		dispatcherMock:   dispatcherMock,
		tkTemplateMock:   tkTemplateMock,
		loggerMock:       loggerMock,
	}
}

func TestUseCase_GetInfo(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_change_schedule_dto.GetInfoCorrectScheduleRequest{
			EmployeeID: 0,
			Dates:      nil,
		}

		res, err := tc.GetInfo(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_change_schedule_dto.GetInfoCorrectScheduleRequest{
			EmployeeID: 10,
			Dates:      []time.Time{date},
		}

		days := []*schedule_entity.ScheduleShiftDay{{ID: 1, Day: date}}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, req.Dates).
			Return(days, nil)

		changeShift := &schedule_entity.ScheduleShift{
			Type:    schedule_entity.TYPE_CHANGE,
			BeginAt: date,
			EndAt:   date,
		}
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 200,
			Petition: &petition_entity.Petition{
				ID:             200,
				ScheduleShifts: []*schedule_entity.ScheduleShift{changeShift},
			},
		}
		tc.petitionRepoMock.EXPECT().
			FindOpenedOrApproved(ctx, date, date, gomock.Any(), req.EmployeeID).
			Return([]*petition_correction_schedule_entity.PetitionCorrectionSchedule{correction}, nil)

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
			GetExchangeByPeriod(ctx, date, date, req.EmployeeID, gomock.Any()).
			Return([]*petition_exchange_shift_entity.PetitionExchangeShift{exchange}, nil)

		res, err := tc.GetInfo(ctx, req)
		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.NotEmpty(t, res[0].PetitionExistUrl)
	})
}

func TestUseCase_CreateChangeSchedule(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	userOp := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	validReq := &petition_change_schedule_dto.CreateChangeScheduleRequest{
		EmployeeID: 10,
		Comment:    "Смена графика",
		User:       userOp,
		Days: []*petition_models.DayItem{
			{Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID},
		},
	}

	t.Run("Error_TKViolation_Operator", func(t *testing.T) {
		tc := newTestUseCase(t)

		shiftDays := []*schedule_entity.ScheduleShiftDay{
			{
				Day:       date,
				DayTypeID: schedule_entity.DayTypeWorkID,
				Shift:     &schedule_entity.ScheduleShift{ProjectID: 1},
			},
		}

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, validReq.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(shiftDays, nil)

		violations := []*tk_template_service.Violation{
			{Code: tk_template_service.ViolationCodeShiftDuration, IsCancel: true},
		}

		tc.tkTemplateMock.EXPECT().
			CheckPetition(ctx, gomock.Any()).
			Return(violations, nil)

		err := tc.CreateChangeSchedule(ctx, validReq)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.TKViolationPetitionCreate{}, err)
	})

	t.Run("Error_PlannedVacation", func(t *testing.T) {
		tc := newTestUseCase(t)

		reqVacation := &petition_change_schedule_dto.CreateChangeScheduleRequest{
			EmployeeID: 10,
			User:       userOp,
			Days: []*petition_models.DayItem{
				{Date: types.Date(date), DayType: schedule_entity.VacationDayTypeID},
			},
		}

		// ТК-проверка пропускается (shiftDays пустые)
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, reqVacation.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		err := tc.CreateChangeSchedule(ctx, reqVacation)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PlannedVacationPetitionCreate{}, err)
	})

	t.Run("Error_ShiftDaysNotExist", func(t *testing.T) {
		tc := newTestUseCase(t)

		// 1. ТК-проверка пропускается
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, validReq.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		// 2. Основные дни отсутствуют
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, validReq.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		err := tc.CreateChangeSchedule(ctx, validReq)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.ScheduleShiftDaysNotExist{}, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		emp := &employee_entity.Employee{ID: 10, Fio: "Оператор О.О."}
		proj := &project_entity.Project{ID: 1}
		dayType := &schedule_entity.ScheduleDayType{ID: schedule_entity.DayTypeDayOffID}

		days := []*schedule_entity.ScheduleShiftDay{
			{
				ID:        1,
				Day:       date,
				DayTypeID: schedule_entity.DayTypeDayOffID,
				DayType:   dayType,
				Shift: &schedule_entity.ScheduleShift{
					EmployeeID:      10,
					ProjectID:       1,
					ProjectSchemeID: 1,
					Employee:        emp,
					Project:         proj,
				},
			},
		}

		// 1. ТК-проверка пропускается
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, validReq.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		// 2. Поиск дней заявки
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, validReq.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(days, nil)

		// 3. Проверка граничных дней
		tc.shiftDayRepoMock.EXPECT().
			GetSiblings(ctx, gomock.Any()).
			Return(nil, nil).
			Times(2)

		// 4. Транзакция создания заявки
		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			}).
			Times(2)

		tc.shiftRepoMock.EXPECT().
			StorePetitionV2(ctx, gomock.Any()).
			Return(&schedule_entity.ScheduleShift{ID: 101}, nil).
			Times(2)

		tc.petitionRepoMock.EXPECT().
			CreatePetition(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, p *petition_entity.Petition) error {
				p.ID = 1
				return nil
			})

		tc.petitionRepoMock.EXPECT().CreatePetitionScheduleShift(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateCorrectionSchedule(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateComment(ctx, gomock.Any()).Return(nil)

		// 5. Аудит
		correctionCreated := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			ID:         1,
			PetitionID: 1,
			OperatorID: 10,
			Operator:   emp,
			Petition: &petition_entity.Petition{
				ID: 1,
				Type: &petition_entity.PetitionType{
					Title: "Изменение текущего графика",
				},
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{
						BeginAt: date,
						EndAt:   date,
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, 1).
			Return(correctionCreated, nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.CreateChangeSchedule(ctx, validReq)
		assert.NoError(t, err)
	})
}

func TestUseCase_CreateSideSchedule(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	userOp := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	t.Run("Error_IntersectWorkShifts", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_change_schedule_dto.CreateSideScheduleRequest{
			EmployeeID: 10,
			User:       userOp,
			Days: []*petition_models.DayItem{
				{
					Date:    types.Date(date),
					DayType: schedule_entity.DayTypeWorkID,
					Shifts: []*petition_models.ShiftItem{
						{
							TimeStart: types.ShortTime(time.Date(1, 1, 1, 8, 0, 0, 0, time.UTC)),
							TimeEnd:   types.ShortTime(time.Date(1, 1, 1, 12, 0, 0, 0, time.UTC)),
						},
					},
				},
			},
		}

		// 1. ТК-проверка пропускается
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		// 2. Реальный день с пересекающейся сменой
		existingDay := &schedule_entity.ScheduleShiftDay{Day: date}
		existingDay.AddWorkShift(96, 143)

		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{existingDay}, nil)

		err := tc.CreateSideSchedule(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionScheduleIntersect{}, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_change_schedule_dto.CreateSideScheduleRequest{
			EmployeeID: 10,
			Comment:    "Подработка в выходной",
			User:       userOp,
			Days: []*petition_models.DayItem{
				{
					Date:    types.Date(date),
					DayType: schedule_entity.DayTypeWorkID,
					Shifts: []*petition_models.ShiftItem{
						{
							TimeStart: types.ShortTime(time.Date(1, 1, 1, 8, 0, 0, 0, time.UTC)),
							TimeEnd:   types.ShortTime(time.Date(1, 1, 1, 12, 0, 0, 0, time.UTC)),
							Duration:  4.0,
						},
					},
				},
			},
		}

		emp := &employee_entity.Employee{ID: 10, Fio: "Оператор О.О."}
		proj := &project_entity.Project{ID: 1}
		dayTypeOff := &schedule_entity.ScheduleDayType{ID: schedule_entity.DayTypeDayOffID}

		dayOff := &schedule_entity.ScheduleShiftDay{
			ID:        1,
			Day:       date,
			DayTypeID: schedule_entity.DayTypeDayOffID,
			DayType:   dayTypeOff,
			Shift: &schedule_entity.ScheduleShift{
				EmployeeID:      10,
				Employee:        emp,
				ProjectID:       1,
				Project:         proj,
				ProjectSchemeID: 1,
			},
		}

		// 1. ТК-проверка пропускается
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return(nil, nil)

		// 2. Получение дней
		tc.shiftDayRepoMock.EXPECT().
			FindByOperatorDates(ctx, req.EmployeeID, schedule_entity.TYPE_REAL, gomock.Any()).
			Return([]*schedule_entity.ScheduleShiftDay{dayOff}, nil)

		// 3. Проверка граничных дней
		tc.shiftDayRepoMock.EXPECT().
			GetSiblings(ctx, gomock.Any()).
			Return(nil, nil).
			Times(2)

		// 4. Транзакция
		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			}).
			Times(2)

		tc.shiftRepoMock.EXPECT().
			StorePetitionV2(ctx, gomock.Any()).
			Return(&schedule_entity.ScheduleShift{ID: 201}, nil).
			Times(2)

		tc.petitionRepoMock.EXPECT().
			CreatePetition(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, p *petition_entity.Petition) error {
				p.ID = 1
				return nil
			})

		tc.petitionRepoMock.EXPECT().CreatePetitionScheduleShift(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateCorrectionSchedule(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateComment(ctx, gomock.Any()).Return(nil)

		// 5. Аудит
		correctionCreated := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			ID:         1,
			PetitionID: 1,
			OperatorID: 10,
			Operator:   emp,
			Petition: &petition_entity.Petition{
				ID: 1,
				Type: &petition_entity.PetitionType{
					Title: "Подработка",
				},
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{
						BeginAt: date,
						EndAt:   date,
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, 1).
			Return(correctionCreated, nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.CreateSideSchedule(ctx, req)
		assert.NoError(t, err)
	})
}

func TestUseCase_GetCorrectionScheduleList(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_change_schedule_dto.GetCorrectionScheduleListRequest{
			TypeIDList: []petition_entity.TypeID{9999},
		}

		res, err := tc.GetCorrectionScheduleList(ctx, req, nil)
		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		req := &petition_change_schedule_dto.GetCorrectionScheduleListRequest{
			TypeIDList: []petition_entity.TypeID{petition_entity.TypeChangeSchedule},
		}

		shift := &schedule_entity.ScheduleShift{
			Project: &project_entity.Project{
				Title: "Проект",
				Group: &project_entity.ProjectGroup{Title: "Группа"},
			},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Operator: &employee_entity.Employee{Fio: "Иванов"},
			Petition: &petition_entity.Petition{
				ID:             1,
				Author:         &employee_entity.Employee{Fio: "Петров"},
				Status:         &petition_entity.PetitionStatus{ID: 1, Title: "В работе"},
				ScheduleShifts: []*schedule_entity.ScheduleShift{shift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionScheduleList(ctx, req, nil).
			Return([]*petition_correction_schedule_entity.PetitionCorrectionSchedule{correction}, nil)

		res, err := tc.GetCorrectionScheduleList(ctx, req, nil)
		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.Equal(t, "Иванов", res[0].Operator)
	})
}

func TestUseCase_GetCorrectionSchedule(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)

	t.Run("Error_AccessDenied", func(t *testing.T) {
		tc := newTestUseCase(t)

		foreignUser := &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleOp}
		req := &petition_change_schedule_dto.GetCorrectionScheduleRequest{
			ID:   1,
			User: foreignUser,
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{OperatorID: 10}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.ID).
			Return(correction, nil)

		res, err := tc.GetCorrectionSchedule(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
		assert.Nil(t, res)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		ownerUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
		req := &petition_change_schedule_dto.GetCorrectionScheduleRequest{
			ID:   1,
			User: ownerUser,
		}

		targetDay := &schedule_entity.ScheduleShiftDay{
			ID:        50,
			Day:       date,
			DayTypeID: schedule_entity.DayTypeWorkID,
		}
		targetWS := &schedule_entity.ScheduleWorkShift{
			Day:   targetDay,
			Begin: 96,
			End:   143,
		}
		targetDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{targetWS}

		shift := &schedule_entity.ScheduleShift{
			ID:        101,
			ProjectID: 1,
			Type:      schedule_entity.TYPE_CHANGE,
			BeginAt:   date,
			EndAt:     date,
			Project:   &project_entity.Project{ID: 1, Title: "Проект", Group: &project_entity.ProjectGroup{Title: "Группа"}},
			Days:      []*schedule_entity.ScheduleShiftDay{targetDay},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			OperatorID: 10,
			Operator:   &employee_entity.Employee{ID: 10, Fio: "Оператор"},
			Petition: &petition_entity.Petition{
				ID:             1,
				Author:         &employee_entity.Employee{Fio: "Автор"},
				Type:           &petition_entity.PetitionType{ID: 1, Title: "Изменение графика"},
				Status:         &petition_entity.PetitionStatus{ID: 1, Title: "В работе"},
				ScheduleShifts: []*schedule_entity.ScheduleShift{shift},
			},
		}

		tc.petitionRepoMock.EXPECT().GetCorrectionSchedule(ctx, req.ID).Return(correction, nil)

		startOfMonth := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
		endOfMonth := time.Date(2024, time.May, 31, 0, 0, 0, 0, time.UTC)

		realDay := schedule_entity.ScheduleShiftDay{
			ID:        500,
			Day:       date,
			DayTypeID: schedule_entity.DayTypeWorkID,
		}
		realWS := &schedule_entity.ScheduleWorkShift{
			Day:   &realDay,
			Begin: 96,
			End:   143,
		}
		realDay.WorkShifts = []*schedule_entity.ScheduleWorkShift{realWS}

		tc.shiftDayRepoMock.EXPECT().
			FindRealShiftDays(ctx, startOfMonth, endOfMonth, nil, []int{10}, nil, nil, false).
			Return([]schedule_entity.ScheduleShiftDay{realDay}, nil)

		tc.tkTemplateMock.EXPECT().CheckPetition(ctx, gomock.Any()).Return(nil, nil)

		res, err := tc.GetCorrectionSchedule(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
	})
}
