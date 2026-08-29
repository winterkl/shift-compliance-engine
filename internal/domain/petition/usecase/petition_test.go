package petition_usecase_test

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
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	petition_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/mocks"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

type testUseCase struct {
	*petition_usecase.UseCase
	ctrl             *gomock.Controller
	trmMock          *domain.MockTransactionManager
	petitionRepoMock *petition_mocks.MockiPetitionRepo
	auditMock        *domain.MockAudit
}

func newTestUseCase(t *testing.T) *testUseCase {
	ctrl := gomock.NewController(t)
	trmMock := domain.NewMockTransactionManager(ctrl)
	petitionRepoMock := petition_mocks.NewMockiPetitionRepo(ctrl)
	auditMock := domain.NewMockAudit(ctrl)

	uc := petition_usecase.New(trmMock, petitionRepoMock, auditMock)

	return &testUseCase{
		UseCase:          uc,
		ctrl:             ctrl,
		trmMock:          trmMock,
		petitionRepoMock: petitionRepoMock,
		auditMock:        auditMock,
	}
}

func TestUseCase_Transition(t *testing.T) {
	ctx := context.Background()

	reqData := &petition_dto.TransitionRequest{
		PetitionID:   1,
		TransitionID: petition_models.InProgress,
		Comment:      "Беру в работу",
		User:         &domain.UserIdentity{ID: 42},
	}

	t.Run("Error_CheckPermissionFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		transitionMock := petition_mocks.NewMockIPetitionTransition(tc.ctrl)

		permissionErr := &apperrors.PetitionAccessDenied{}
		transitionMock.EXPECT().
			CheckTransitionPermission(reqData).
			Return(permissionErr)

		err := tc.Transition(ctx, transitionMock, reqData)

		assert.Equal(t, permissionErr, err)
	})

	t.Run("Success_AllOptionalFieldsPresent", func(t *testing.T) {
		tc := newTestUseCase(t)
		transitionMock := petition_mocks.NewMockIPetitionTransition(tc.ctrl)

		petition := &petition_entity.Petition{
			ID:        1,
			Changes:   []*petition_entity.PetitionChange{{ID: 10}},
			Watchers:  []*employee_entity.Employee{{ID: 20}},
			Approvers: []*employee_entity.Employee{{ID: 30}},
		}

		transitionMock.EXPECT().CheckTransitionPermission(reqData).Return(nil)
		transitionMock.EXPECT().SetTransitionParam(reqData)
		transitionMock.EXPECT().TakePetition().Return(petition)

		// Мокаем выполнение внутри транзакции
		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateComment(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, petition.Changes).Return(nil)
		tc.petitionRepoMock.EXPECT().UpsertWatchers(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().UpsertApprovers(ctx, petition).Return(nil)

		err := tc.Transition(ctx, transitionMock, reqData)
		assert.NoError(t, err)
	})

	t.Run("Success_Minimal_NoOptionals", func(t *testing.T) {
		tc := newTestUseCase(t)
		transitionMock := petition_mocks.NewMockIPetitionTransition(tc.ctrl)

		minimalReq := &petition_dto.TransitionRequest{
			PetitionID: 1,
			Comment:    "", // без комментария
			User:       &domain.UserIdentity{ID: 42},
		}

		petition := &petition_entity.Petition{
			ID:        1,
			Changes:   nil,
			Watchers:  nil,
			Approvers: nil,
		}

		transitionMock.EXPECT().CheckTransitionPermission(minimalReq).Return(nil)
		transitionMock.EXPECT().SetTransitionParam(minimalReq)
		transitionMock.EXPECT().TakePetition().Return(petition)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		// Опциональные методы (CreateComment, Upsert... и т.д.) вызываться не должны

		err := tc.Transition(ctx, transitionMock, minimalReq)
		assert.NoError(t, err)
	})

	t.Run("Error_UpdatePetitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		transitionMock := petition_mocks.NewMockIPetitionTransition(tc.ctrl)

		petition := &petition_entity.Petition{ID: 1}

		transitionMock.EXPECT().CheckTransitionPermission(reqData).Return(nil)
		transitionMock.EXPECT().SetTransitionParam(reqData)
		transitionMock.EXPECT().TakePetition().Return(petition)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		dbErr := errors.New("database update error")
		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(dbErr)

		err := tc.Transition(ctx, transitionMock, reqData)
		assert.Error(t, err)
	})
}

func TestUseCase_GetCommentPresets(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.GetCommentPresetsRequest{
			PetitionID:   0, // Ошибка валидации
			TransitionID: petition_models.InProgress,
		}

		presets, err := tc.GetCommentPresets(ctx, req)
		assert.Error(t, err)
		assert.Empty(t, presets)
	})

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.GetCommentPresetsRequest{
			PetitionID:   1,
			TransitionID: petition_models.InProgress,
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, req.PetitionID).
			Return(nil, errors.New("not found"))

		presets, err := tc.GetCommentPresets(ctx, req)
		assert.Error(t, err)
		assert.Empty(t, presets)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.GetCommentPresetsRequest{
			PetitionID:   1,
			TransitionID: petition_models.InProgress,
		}

		petition := &petition_entity.Petition{
			ID:     1,
			TypeID: petition_entity.TypeChangeSchedule,
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, req.PetitionID).
			Return(petition, nil)

		presets, err := tc.GetCommentPresets(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, presets)
	})
}

func TestUseCase_GetPermission(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.GetPermissionRequest{PetitionID: 0}
		resp, err := tc.GetPermission(ctx, req)

		assert.Error(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.GetPermissionRequest{PetitionID: 1, User: user}

		tc.petitionRepoMock.EXPECT().
			GetPetitionPermission(ctx, req.PetitionID).
			Return(nil, errors.New("db error"))

		resp, err := tc.GetPermission(ctx, req)
		assert.Error(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Success_FiltersAllowedTransitionsAndActions", func(t *testing.T) {
		tc := newTestUseCase(t)
		permissionMock := petition_mocks.NewMockIPetitionPermission(tc.ctrl)

		req := &petition_dto.GetPermissionRequest{PetitionID: 1, User: user}

		tc.petitionRepoMock.EXPECT().
			GetPetitionPermission(ctx, req.PetitionID).
			Return(permissionMock, nil)

		// Настраиваем: переход InProgress разрешен, остальные запрещены
		permissionMock.EXPECT().
			ExamTransitionPermission(petition_models.InProgress, user).
			Return(nil)
		permissionMock.EXPECT().
			ExamTransitionPermission(gomock.Not(petition_models.InProgress), user).
			Return(errors.New("denied")).
			AnyTimes()

		// Настраиваем: действие AddComment разрешено, остальные запрещены
		permissionMock.EXPECT().
			CheckActionPermission(petition_models.AddComment, user).
			Return(nil)
		permissionMock.EXPECT().
			CheckActionPermission(gomock.Not(petition_models.AddComment), user).
			Return(errors.New("denied")).
			AnyTimes()

		resp, err := tc.GetPermission(ctx, req)

		assert.NoError(t, err)
		assert.True(t, resp.Transitions[petition_models.InProgress])
		assert.False(t, resp.Transitions[petition_models.Approve])
		assert.True(t, resp.Actions[petition_models.AddComment])
		assert.False(t, resp.Actions[petition_models.EditShift])
	})
}

func TestUseCase_GetAuthorSelectList(t *testing.T) {
	ctx := context.Background()
	typeID := petition_entity.TypeChangeSchedule

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		petitions := []*petition_entity.Petition{
			{AuthorID: 1, Author: &employee_entity.Employee{Fio: "Иванов"}},
		}

		tc.petitionRepoMock.EXPECT().
			GetAuthorSelectList(ctx, typeID).
			Return(petitions, nil)

		res, err := tc.GetAuthorSelectList(ctx, typeID)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.Equal(t, "Иванов", res[0].Title)
	})

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetAuthorSelectList(ctx, typeID).
			Return(nil, errors.New("db error"))

		res, err := tc.GetAuthorSelectList(ctx, typeID)

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestUseCase_GetPerformerSelectList(t *testing.T) {
	ctx := context.Background()
	typeID := petition_entity.TypeChangeSchedule

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		petitions := []*petition_entity.Petition{
			{PerformerID: 2, Performer: &employee_entity.Employee{Fio: "Петров"}},
		}

		tc.petitionRepoMock.EXPECT().
			GetPerformerSelectList(ctx, typeID).
			Return(petitions, nil)

		res, err := tc.GetPerformerSelectList(ctx, typeID)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 2, res[0].ID)
		assert.Equal(t, "Петров", res[0].Title)
	})

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetPerformerSelectList(ctx, typeID).
			Return(nil, errors.New("db error"))

		res, err := tc.GetPerformerSelectList(ctx, typeID)

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestUseCase_RemovePetitionScheduleShiftDay(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 100}

	validReq := &petition_dto.RemovePetitionScheduleShiftDayRequest{
		PetitionID: 1,
		DayID:      50,
		User:       user,
	}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		invalidReq := &petition_dto.RemovePetitionScheduleShiftDayRequest{
			PetitionID: 0,
			DayID:      50,
		}

		err := tc.RemovePetitionScheduleShiftDay(ctx, invalidReq)
		assert.Error(t, err)
	})

	t.Run("Error_GetPetitionFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, validReq.PetitionID).
			Return(nil, errors.New("not found"))

		err := tc.RemovePetitionScheduleShiftDay(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Success_DayFoundAndRemoved", func(t *testing.T) {
		tc := newTestUseCase(t)

		petition := &petition_entity.Petition{
			ID: 1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_CHANGE, // IsChange() == true
					Days: []*schedule_entity.ScheduleShiftDay{
						{ID: 50, Day: time.Now()},
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, validReq.PetitionID).
			Return(petition, nil)

		tc.petitionRepoMock.EXPECT().
			RemovePetitionScheduleShiftDay(ctx, validReq.DayID).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.RemovePetitionScheduleShiftDay(ctx, validReq)
		assert.NoError(t, err)
	})

	t.Run("Success_AuditErrorDoesNotBreakFlow", func(t *testing.T) {
		tc := newTestUseCase(t)

		petition := &petition_entity.Petition{
			ID: 1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_SIDE, // IsSide() == true
					Days: []*schedule_entity.ScheduleShiftDay{
						{ID: 50, Day: time.Now()},
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, validReq.PetitionID).
			Return(petition, nil)

		tc.petitionRepoMock.EXPECT().
			RemovePetitionScheduleShiftDay(ctx, validReq.DayID).
			Return(nil)

		// Ошибка аудита логируется, но сам метод возвращает nil
		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(errors.New("audit service unavailable"))

		err := tc.RemovePetitionScheduleShiftDay(ctx, validReq)
		assert.NoError(t, err)
	})

	t.Run("Error_DayNotFoundInShifts", func(t *testing.T) {
		tc := newTestUseCase(t)

		petition := &petition_entity.Petition{
			ID: 1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_CHANGE,
					Days: []*schedule_entity.ScheduleShiftDay{
						{ID: 999}, // ID не совпадает с req.DayID (50)
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, validReq.PetitionID).
			Return(petition, nil)

		err := tc.RemovePetitionScheduleShiftDay(ctx, validReq)
		assert.Equal(t, &apperrors.ScheduleShiftDayNotFound{ID: 50}, err)
	})

	t.Run("Error_RemoveRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		petition := &petition_entity.Petition{
			ID: 1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_CHANGE,
					Days: []*schedule_entity.ScheduleShiftDay{
						{ID: 50},
					},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPetition(ctx, validReq.PetitionID).
			Return(petition, nil)

		tc.petitionRepoMock.EXPECT().
			RemovePetitionScheduleShiftDay(ctx, validReq.DayID).
			Return(errors.New("delete error"))

		err := tc.RemovePetitionScheduleShiftDay(ctx, validReq)
		assert.Error(t, err)
	})
}
