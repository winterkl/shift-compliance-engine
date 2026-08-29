package petition_exchange_shift_usecase

import (
	"context"
	"errors"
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
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"go.uber.org/mock/gomock"
)

func TestUseCase_AddComment(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "", // Пустой комментарий
			User:       user,
		}

		err := tc.AddComment(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_GetExchangeShiftFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "Текст комментария",
			User:       user,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(nil, errors.New("not found"))

		err := tc.AddComment(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_PermissionDenied", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "Текст комментария",
			User:       user,
		}

		// Заявка закрыта (комментарии запрещены)
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusCanceled,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		err := tc.AddComment(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionResolutionClosed{}, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "Новый комментарий",
			User:       user,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				AuthorID: 10, // Автор может комментировать
				StatusID: petition_entity.StatusWaitingExchange,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.PetitionID).
			Return(exchange, nil)

		tc.petitionRepoMock.EXPECT().
			CreateComment(ctx, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.AddComment(ctx, req)
		assert.NoError(t, err)
	})
}

func TestUseCase_Participate(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	operatorUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	req := &petition_exchange_shift_dto.ParticipateRequest{
		ID:          1,
		User:        operatorUser,
		ExchangeDay: &petition_models.DayItem{ID: 50, Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID},
	}

	t.Run("Error_PermissionDenied_AuthorCannotParticipate", func(t *testing.T) {
		tc := newTestUseCase(t)

		// Пользователь 10 является автором заявки -> отклик запрещен
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID: 1,
			Petition: &petition_entity.Petition{
				AuthorID: 10,
				StatusID: petition_entity.StatusWaitingExchange,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.ID).
			Return(exchange, nil)

		err := tc.Participate(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Error_ProjectLinkNotAllowed", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID:         1,
			OperatorID: 99,
			Petition: &petition_entity.Petition{
				AuthorID:       99,
				StatusID:       petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.ID).
			Return(exchange, nil)

		// Смена оператора из проекта 2 (отличается от проекта 1)
		operatorDay := schedule_entity.ScheduleShiftDay{
			ID: 50,
			Shift: &schedule_entity.ScheduleShift{
				ProjectID: 2,
			},
		}

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, req.ExchangeDay.ID).
			Return(operatorDay, nil)

		// Связь между проектами отсутствует
		tc.projectLinkRepoMock.EXPECT().
			GetLinks(ctx, 1).
			Return([]*project_entity.ProjectLinkExchanges{}, nil)

		err := tc.Participate(ctx, req)
		assert.Error(t, err)
		var expectedErr *apperrors.ProjectLinkExchangeIsNotAllowed
		assert.ErrorAs(t, err, &expectedErr)
	})

	t.Run("Success_SameProject", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID:         1,
			OperatorID: 99,
			Petition: &petition_entity.Petition{
				ID:             1,
				AuthorID:       99,
				StatusID:       petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.ID).
			Return(exchange, nil)

		// Смена оператора из того же проекта 1 (проверка связей пропускается)
		operatorDay := schedule_entity.ScheduleShiftDay{
			ID: 50,
			Shift: &schedule_entity.ScheduleShift{
				ProjectSchemeID: 10,
				ProjectID:       1,
			},
		}

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, req.ExchangeDay.ID).
			Return(operatorDay, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		storedShift := &schedule_entity.ScheduleShift{ID: 100}
		tc.shiftRepoMock.EXPECT().
			StorePetitionV2(ctx, gomock.Any()).
			Return(storedShift, nil)

		tc.petitionRepoMock.EXPECT().
			CreateParticipant(ctx, gomock.Any()).
			Return(nil)

		tc.petitionRepoMock.EXPECT().
			CreateChangeList(ctx, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().
			Ring(gomock.Any(), gomock.Any()).
			Return(nil)

		err := tc.Participate(ctx, req)
		assert.NoError(t, err)

		// Проверяем добавление участника и фиксацию отклика
		assert.Len(t, exchange.ExchangeParticipants, 1)
		assert.Equal(t, 100, exchange.ExchangeParticipants[0].ScheduleShiftID)
		assert.Len(t, exchange.Petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyParticipants, exchange.Petition.Changes[0].PropertyID)
	})

	t.Run("Success_DifferentProjectWithValidLink", func(t *testing.T) {
		tc := newTestUseCase(t)

		authorShift := &schedule_entity.ScheduleShift{
			ProjectID: 1,
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			ID:         1,
			OperatorID: 99,
			Petition: &petition_entity.Petition{
				ID:             1,
				AuthorID:       99,
				StatusID:       petition_entity.StatusWaitingExchange,
				ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShift(ctx, req.ID).
			Return(exchange, nil)

		operatorDay := schedule_entity.ScheduleShiftDay{
			ID: 50,
			Shift: &schedule_entity.ScheduleShift{
				ProjectSchemeID: 10,
				ProjectID:       2, // Другой проект
			},
		}

		tc.shiftDayRepoMock.EXPECT().
			Get(ctx, req.ExchangeDay.ID).
			Return(operatorDay, nil)

		// Разрешенная связь проектов 1 -> 2
		projectLinks := []*project_entity.ProjectLinkExchanges{
			{RelatedProjectID: 2},
		}
		tc.projectLinkRepoMock.EXPECT().
			GetLinks(ctx, 1).
			Return(projectLinks, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.shiftRepoMock.EXPECT().StorePetitionV2(ctx, gomock.Any()).Return(&schedule_entity.ScheduleShift{ID: 200}, nil)
		tc.petitionRepoMock.EXPECT().CreateParticipant(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)
		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)

		err := tc.Participate(ctx, req)
		assert.NoError(t, err)
	})
}
