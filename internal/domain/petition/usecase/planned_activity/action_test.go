package petition_planned_activity_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	"go.uber.org/mock/gomock"
)

func TestUseCase_AddWatchers(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddWatchersRequest{
			PetitionID: 0, // Ошибка валидации
			User:       user,
		}

		err := tc.AddWatchers(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_PermissionDenied", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddWatchersRequest{
			PetitionID:    1,
			WatcherIDList: []int{20},
			User:          user,
		}

		// В статусе StatusProvidedFeedback добавление наблюдателей запрещено
		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusProvidedFeedback,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		err := tc.AddWatchers(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Error_EmployeeRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddWatchersRequest{
			PetitionID:    1,
			WatcherIDList: []int{20},
			User:          user,
		}

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, 20).
			Return(employee_entity.Employee{}, errors.New("employee not found"))

		err := tc.AddWatchers(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddWatchersRequest{
			PetitionID:    1,
			WatcherIDList: []int{20},
			User:          user,
		}

		petition := &petition_entity.Petition{
			ID:       1,
			StatusID: petition_entity.StatusInProgress,
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		watcherEmp := employee_entity.Employee{ID: 20, Fio: "Наблюдатель Н.Н."}
		tc.employeeRepoMock.EXPECT().
			Get(ctx, 20).
			Return(watcherEmp, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().UpsertWatchers(ctx, petition).Return(nil)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.AddWatchers(ctx, req)
		assert.NoError(t, err)

		// Проверяем фиксацию наблюдателя и изменения в заявке
		assert.Len(t, petition.Watchers, 1)
		assert.Equal(t, 20, petition.Watchers[0].ID)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyWatchers, petition.Changes[0].PropertyID)
		assert.Equal(t, "Наблюдатель Н.Н.", petition.Changes[0].ValueTo)
	})
}

func TestUseCase_AddComment(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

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

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "Новый комментарий",
			User:       user,
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.petitionRepoMock.EXPECT().
			CreateComment(ctx, gomock.Any()).
			Return(errors.New("db error"))

		err := tc.AddComment(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddCommentRequest{
			PetitionID: 1,
			Comment:    "Новый комментарий",
			User:       user,
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.petitionRepoMock.EXPECT().
			CreateComment(ctx, gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.AddComment(ctx, req)
		assert.NoError(t, err)
	})
}

func TestUseCase_EditPerformer(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_PermissionDenied_RoleOpCannotEditPerformer", func(t *testing.T) {
		tc := newTestUseCase(t)
		userOp := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

		req := &petition_dto.EditPerformerRequest{
			PetitionID:  1,
			PerformerID: 55,
			User:        userOp,
		}

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		err := tc.EditPerformer(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Error_EmployeeRepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)
		userPlan := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

		req := &petition_dto.EditPerformerRequest{
			PetitionID:  1,
			PerformerID: 55,
			User:        userPlan,
		}

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, 55).
			Return(employee_entity.Employee{}, errors.New("performer not found"))

		err := tc.EditPerformer(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)
		userPlan := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

		req := &petition_dto.EditPerformerRequest{
			PetitionID:  1,
			PerformerID: 55,
			Comment:     "Назначаю планировщика",
			User:        userPlan,
		}

		petition := &petition_entity.Petition{
			ID:          1,
			StatusID:    petition_entity.StatusInProgress,
			PerformerID: 12,
			Performer:   &employee_entity.Employee{Fio: "Старый планировщик"},
		}

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetPlannedActivity(ctx, req.PetitionID).
			Return(pa, nil)

		newPerformer := employee_entity.Employee{ID: 55, Fio: "Новый планировщик"}
		tc.employeeRepoMock.EXPECT().
			Get(ctx, 55).
			Return(newPerformer, nil)

		tc.trmMock.EXPECT().
			Do(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
				return fn(ctx)
			})

		tc.petitionRepoMock.EXPECT().UpdatePetition(ctx, petition).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateComment(ctx, gomock.Any()).Return(nil)
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.EditPerformer(ctx, req)
		assert.NoError(t, err)

		// Проверяем фиксацию нового исполнителя
		assert.Equal(t, 55, petition.PerformerID)
		assert.Equal(t, &newPerformer, petition.Performer)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyPerformer, petition.Changes[0].PropertyID)
		assert.Equal(t, "Старый планировщик", petition.Changes[0].ValueFrom)
		assert.Equal(t, "Новый планировщик", petition.Changes[0].ValueTo)
	})
}
