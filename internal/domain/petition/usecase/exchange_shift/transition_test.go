package petition_exchange_shift_usecase

import (
	"context"
	"errors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

func TestUseCase_Transitions_Cancel(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 0, // Ошибка
			User:       user,
		}

		err := tc.Cancel(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_GetExchangeShiftFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(nil, errors.New("not found"))

		err := tc.Cancel(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       5,
			StatusID: petition_exchange_shift_entity.WaitExchangeStatus, // будет отменен
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		// Проверяем вызов обновления участников со статусом CancelExchangeStatus
		tc.petitionRepoMock.EXPECT().
			UpdateParticipants(ctx, exchange.ExchangeParticipants).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.Cancel(ctx, req)
		assert.NoError(t, err)
		assert.Equal(t, petition_exchange_shift_entity.CancelExchangeStatus, participant.StatusID)
	})
}

func TestUseCase_Transitions_Decline(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleSv}

	t.Run("Error_TransitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(errors.New("cannot decline"))

		err := tc.Decline(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.TransitionRequest{
			PetitionID: 1,
			User:       user,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{PetitionID: 1}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.Decline(ctx, req)
		assert.NoError(t, err)
	})
}

func TestUseCase_Transitions_Approve(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleSv}

	validReq := &petition_dto.TransitionRequest{
		PetitionID: 1,
		User:       user,
	}

	t.Run("Error_EmptyAuthorShift", func(t *testing.T) {
		tc := newTestUseCase(t)

		// Заявка без смены автора
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{nil},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, validReq.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		err := tc.Approve(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Error_NoAcceptedParticipant", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			EmployeeID: 10,
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		// Заявка со сменой автора, но без принятого отклика
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: nil, // нет принятого отклика
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, validReq.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		authorDay := schedule_entity.ScheduleShiftDay{Day: date}
		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, authorShift.EmployeeID, schedule_entity.TYPE_REAL, date).
			Return(authorDay, nil)

		err := tc.Approve(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Success_SameProject", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID:  1,
			EmployeeID: 10,
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		operatorShift := &schedule_entity.ScheduleShift{
			ProjectID:  1, // Тот же проект
			EmployeeID: 20,
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
			ScheduleShift: operatorShift,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, validReq.PetitionID).
			Return(exchange, nil)

		// trm.Do вызывается 2 раза (внешний в Approve и внутренний в approveExchange)
		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			}).
			Times(2)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		authorDay := schedule_entity.ScheduleShiftDay{
			Day:   date,
			Shift: &schedule_entity.ScheduleShift{ProjectID: 1},
		}
		operatorDay := schedule_entity.ScheduleShiftDay{
			Day:   date,
			Shift: &schedule_entity.ScheduleShift{ProjectID: 1},
		}

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, authorShift.EmployeeID, schedule_entity.TYPE_REAL, date).
			Return(authorDay, nil)

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, operatorShift.EmployeeID, schedule_entity.TYPE_REAL, date).
			Return(operatorDay, nil)

		// Сохранение смен через shiftDayRepo.Store (т.к. проекты одинаковые)
		tc.shiftDayRepoMock.EXPECT().
			Store(ctx, gomock.Any()).
			Return(nil).
			Times(2)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.Approve(ctx, validReq)
		assert.NoError(t, err)
	})

	t.Run("Success_DifferentProject", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID:  1,
			EmployeeID: 10,
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		operatorShift := &schedule_entity.ScheduleShift{
			ProjectID:  2, // Разные проекты!
			EmployeeID: 20,
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
			ScheduleShift: operatorShift,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, validReq.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			}).
			Times(2)

		tc.petitionUCMock.EXPECT().
			Transition(ctx, exchange, gomock.Any()).
			Return(nil)

		authorDay := schedule_entity.ScheduleShiftDay{
			Day:     date,
			ShiftID: 101,
			Shift:   &schedule_entity.ScheduleShift{ID: 101, ProjectID: 1},
		}
		operatorDay := schedule_entity.ScheduleShiftDay{
			Day:     date,
			ShiftID: 202,
			Shift:   &schedule_entity.ScheduleShift{ID: 202, ProjectID: 2},
		}

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, authorShift.EmployeeID, schedule_entity.TYPE_REAL, date).
			Return(authorDay, nil)

		tc.shiftDayRepoMock.EXPECT().
			GetByOperatorDate(ctx, operatorShift.EmployeeID, schedule_entity.TYPE_REAL, date).
			Return(operatorDay, nil)

		// Поиск оригинальных графиков для деления (SplitShifts)
		tc.shiftRepoMock.EXPECT().
			FindByID(ctx, 101).
			Return(&schedule_entity.ScheduleShift{ID: 101, BeginAt: date, EndAt: date, Days: []*schedule_entity.ScheduleShiftDay{&authorDay}}, nil)

		tc.shiftRepoMock.EXPECT().
			FindByID(ctx, 202).
			Return(&schedule_entity.ScheduleShift{ID: 202, BeginAt: date, EndAt: date, Days: []*schedule_entity.ScheduleShiftDay{&operatorDay}}, nil)

		// Сохранение смен через shiftRepo.Store
		tc.shiftRepoMock.EXPECT().
			Store(ctx, gomock.Any()).
			Return(schedule_entity.ScheduleShift{}, nil).
			Times(2)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.Approve(ctx, validReq)
		assert.NoError(t, err)
	})
}
