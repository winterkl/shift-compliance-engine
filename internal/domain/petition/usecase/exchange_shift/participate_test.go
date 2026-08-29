package petition_exchange_shift_usecase

import (
	"context"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

func TestUseCase_CancelParticipate(t *testing.T) {
	ctx := context.Background()
	operatorUser := &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleOp}

	req := &petition_exchange_shift_dto.TransitionParticipateRequest{
		PetitionID:    1,
		ParticipantID: 100,
		User:          operatorUser,
	}

	t.Run("Error_ParticipantNotFound", func(t *testing.T) {
		tc := newTestUseCase(t)

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: nil, // отклик с ID 100 отсутствует
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		err := tc.CancelParticipate(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
	})

	t.Run("Error_AccessDenied_ForeignUserCannotCancel", func(t *testing.T) {
		tc := newTestUseCase(t)

		// Отклик принадлежит сотруднику 99, а отменяет пользователь 20 (не система)
		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 99},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             &petition_entity.Petition{AuthorID: 10},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		err := tc.CancelParticipate(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			StatusID:      petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 20}, // сотрудник совпадает
		}

		petition := &petition_entity.Petition{ID: 1, AuthorID: 10}
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().UpdateParticipants(ctx, exchange.ExchangeParticipants).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)

		err := tc.CancelParticipate(ctx, req)
		assert.NoError(t, err)
		assert.Equal(t, petition_exchange_shift_entity.CancelExchangeStatus, participant.StatusID)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyParticipants, petition.Changes[0].PropertyID)
	})

	t.Run("Success_AlreadyProcessed_SkipsUpdate", func(t *testing.T) {
		tc := newTestUseCase(t)

		// Статус уже отменен (не WaitExchangeStatus)
		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			StatusID:      petition_exchange_shift_entity.CancelExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 20},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             &petition_entity.Petition{AuthorID: 10},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		// updateParticipate вызываться НЕ должен
		err := tc.CancelParticipate(ctx, req)
		assert.NoError(t, err)
	})
}

func TestUseCase_RefuseParticipate(t *testing.T) {
	ctx := context.Background()
	authorUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
	foreignUser := &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleOp}

	t.Run("Error_AccessDenied_NotAuthor", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_exchange_shift_dto.TransitionParticipateRequest{
			PetitionID:    1,
			ParticipantID: 100,
			User:          foreignUser, // не автор
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 20},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             &petition_entity.Petition{AuthorID: 10}, // автор 10
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		err := tc.RefuseParticipate(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_exchange_shift_dto.TransitionParticipateRequest{
			PetitionID:    1,
			ParticipantID: 100,
			User:          authorUser,
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       100,
			StatusID: petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{
				EmployeeID: 20,
				Employee:   &employee_entity.Employee{Fio: "Откликнувшийся О.О."},
			},
		}

		petition := &petition_entity.Petition{ID: 1, AuthorID: 10}
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().UpdateParticipants(ctx, exchange.ExchangeParticipants).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		err := tc.RefuseParticipate(ctx, req)
		assert.NoError(t, err)
		assert.Equal(t, petition_exchange_shift_entity.RefusedExchangeStatus, participant.StatusID)
	})
}

func TestUseCase_AcceptParticipate(t *testing.T) {
	ctx := context.Background()
	authorUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
	systemEmp := employee_entity.Employee{ID: 777, Login: employee_entity.SystemEmployeeLogin, Fio: "Системный робот"}

	req := &petition_exchange_shift_dto.TransitionParticipateRequest{
		PetitionID:    1,
		ParticipantID: 100,
		User:          authorUser,
	}

	t.Run("Error_AccessDenied_NotAuthor", func(t *testing.T) {
		tc := newTestUseCase(t)

		foreignReq := &petition_exchange_shift_dto.TransitionParticipateRequest{
			PetitionID:    1,
			ParticipantID: 100,
			User:          &domain.UserIdentity{ID: 99}, // Чужой пользователь
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:            100,
			ScheduleShift: &schedule_entity.ScheduleShift{EmployeeID: 20},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             &petition_entity.Petition{AuthorID: 10},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, foreignReq.PetitionID).
			Return(exchange, nil)

		err := tc.AcceptParticipate(ctx, foreignReq)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.AccessDenied{}, err)
	})

	t.Run("Success_AcceptsParticipant_AutoRefusesOtherParticipants", func(t *testing.T) {
		tc := newTestUseCase(t)

		date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
		day := &schedule_entity.ScheduleShiftDay{Day: date}

		// Выбранный отклик (100)
		targetParticipant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       100,
			StatusID: petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{
				EmployeeID: 20,
				Days:       []*schedule_entity.ScheduleShiftDay{day},
				Employee:   &employee_entity.Employee{Fio: "Принятый оператор"},
			},
		}

		// Конкурирующий ожидающий отклик (200) — должен быть автоматически отклонен
		otherParticipant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       200,
			StatusID: petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{
				EmployeeID: 30,
			},
		}

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
			Days:      []*schedule_entity.ScheduleShiftDay{day},
		}

		petition := &petition_entity.Petition{
			ID:             1,
			AuthorID:       10,
			Status:         &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
			ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift}, // Смена автора должна быть задана
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID: 1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{
				targetParticipant,
				otherParticipant,
			},
			Petition: petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.employeeRepoMock.EXPECT().
			GetByLogin(ctx, employee_entity.SystemEmployeeLogin).
			Return(systemEmp, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().UpdateParticipants(ctx, exchange.ExchangeParticipants).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)

		// Для статуса StatusWaitingBossApprove вызывается 1 событие
		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil).
			Times(1)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.AcceptParticipate(ctx, req)
		assert.NoError(t, err)

		// 1. Принятый отклик получил статус AcceptedExchangeStatus
		assert.Equal(t, petition_exchange_shift_entity.AcceptedExchangeStatus, targetParticipant.StatusID)
		// 2. Другой отклик автоматически переведен в RefusedExchangeStatus
		assert.Equal(t, petition_exchange_shift_entity.RefusedExchangeStatus, otherParticipant.StatusID)
		// 3. Статус заявки изменился
		assert.Equal(t, petition_entity.StatusWaitingBossApprove, petition.StatusID)
	})
}
