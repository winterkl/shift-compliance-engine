package petition_correction_schedule_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"go.uber.org/mock/gomock"
)

func TestUseCase_AddWatchers(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.AddWatchersRequest{
			PetitionID: 0, // Ошибка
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

		// Заявка в статусе StatusProvidedFeedback (в нем AddWatcher запрещен)
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusProvidedFeedback,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		// Проверяем добавление наблюдателя и изменения в структуру заявки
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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		tc.petitionRepoMock.EXPECT().
			CreateComment(ctx, gomock.Any()).
			Return(nil)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID: petition_entity.StatusInProgress,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   petition,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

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
		// Используем gomock.Any(), так как AddChange добавляет изменение прямо во время работы метода
		tc.petitionRepoMock.EXPECT().CreateChangeList(ctx, gomock.Any()).Return(nil)

		tc.dispatcherMock.EXPECT().Ring(gomock.Any(), gomock.Any()).Return(nil)
		tc.auditMock.EXPECT().Create(ctx, gomock.Any()).Return(nil)

		err := tc.EditPerformer(ctx, req)
		assert.NoError(t, err)

		// Проверяем фиксацию смены исполнителя
		assert.Equal(t, 55, petition.PerformerID)
		assert.Equal(t, &newPerformer, petition.Performer)
		assert.Len(t, petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyPerformer, petition.Changes[0].PropertyID)
		assert.Equal(t, "Старый планировщик", petition.Changes[0].ValueFrom)
		assert.Equal(t, "Новый планировщик", petition.Changes[0].ValueTo)
	})
}

func TestUseCase_EditShift(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	userPlan := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}

	t.Run("Error_NoEditableShift", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.EditShiftRequest{
			PetitionID: 1,
			Days:       []*petition_models.DayItem{{Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID}},
			User:       userPlan,
		}

		// Заявка без смен типа CHANGE или SIDE -> GetEditableShift вернет ID == 0
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID:       petition_entity.StatusInProgress,
				PerformerID:    10, // чтобы пройти CheckActionPermission
				ScheduleShifts: nil,
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		err := tc.EditShift(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionIncorrectUpdate{}, err)
	})

	t.Run("Error_DayCountMismatch", func(t *testing.T) {
		tc := newTestUseCase(t)

		// В запросе 1 день, а в смене 2 дня
		req := &petition_dto.EditShiftRequest{
			PetitionID: 1,
			Days:       []*petition_models.DayItem{{Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID}},
			User:       userPlan,
		}

		editableShift := &schedule_entity.ScheduleShift{
			ID:   10,
			Type: schedule_entity.TYPE_CHANGE,
			Days: []*schedule_entity.ScheduleShiftDay{
				{Day: date},
				{Day: date.Add(24 * time.Hour)},
			},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				StatusID:       petition_entity.StatusInProgress,
				PerformerID:    10,
				ScheduleShifts: []*schedule_entity.ScheduleShift{editableShift},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		err := tc.EditShift(ctx, req)
		assert.Error(t, err)
		assert.IsType(t, &apperrors.PetitionEditShiftCountDays{}, err)
	})

	t.Run("Success_DaysChanged_SavesViaChangeDays", func(t *testing.T) {
		tc := newTestUseCase(t)

		emp := &employee_entity.Employee{ID: 10}
		proj := &project_entity.Project{ID: 1}

		// Исходный день: Рабочий
		editableDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeWorkID,
			Shift:     &schedule_entity.ScheduleShift{ProjectID: 1}, // для changeDays
		}

		editableShift := &schedule_entity.ScheduleShift{
			ID:              10,
			Type:            schedule_entity.TYPE_CHANGE,
			BeginAt:         date,
			EndAt:           date,
			Days:            []*schedule_entity.ScheduleShiftDay{editableDay},
			EmployeeID:      10,
			Employee:        emp,
			ProjectID:       1,
			Project:         proj,
			ProjectSchemeID: 1,
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:             1,
				TypeID:         petition_entity.TypeChangeSchedule,
				StatusID:       petition_entity.StatusInProgress,
				PerformerID:    10,
				ScheduleShifts: []*schedule_entity.ScheduleShift{editableShift},
			},
		}

		// Новый день: Выходной (дни отличаются, CompareDays == false)
		req := &petition_dto.EditShiftRequest{
			PetitionID: 1,
			Days:       []*petition_models.DayItem{{Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID}},
			User:       userPlan,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		tc.shiftDayRepoMock.EXPECT().
			Store(ctx, gomock.Any()).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.EditShift(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("Success_DaysIdentical_SkipsChangeDays", func(t *testing.T) {
		tc := newTestUseCase(t)

		emp := &employee_entity.Employee{ID: 10}
		proj := &project_entity.Project{ID: 1}

		// Исходный день: Выходной
		editableDay := &schedule_entity.ScheduleShiftDay{
			Day:       date,
			DayTypeID: schedule_entity.DayTypeDayOffID,
		}

		editableShift := &schedule_entity.ScheduleShift{
			ID:              10,
			Type:            schedule_entity.TYPE_CHANGE,
			BeginAt:         date,
			EndAt:           date,
			Days:            []*schedule_entity.ScheduleShiftDay{editableDay},
			EmployeeID:      10,
			Employee:        emp,
			ProjectID:       1,
			Project:         proj,
			ProjectSchemeID: 1,
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:             1,
				TypeID:         petition_entity.TypeChangeSchedule,
				StatusID:       petition_entity.StatusInProgress,
				PerformerID:    10,
				ScheduleShifts: []*schedule_entity.ScheduleShift{editableShift},
			},
		}

		// Новый день в запросе тоже Выходной (дни совпадают, CompareDays == true)
		req := &petition_dto.EditShiftRequest{
			PetitionID: 1,
			Days:       []*petition_models.DayItem{{Date: types.Date(date), DayType: schedule_entity.DayTypeDayOffID}},
			User:       userPlan,
		}

		tc.petitionRepoMock.EXPECT().
			GetCorrectionSchedule(ctx, req.PetitionID).
			Return(correction, nil)

		// changeDays и Store НЕ должны вызываться, только аудит
		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.EditShift(ctx, req)
		assert.NoError(t, err)
	})
}
