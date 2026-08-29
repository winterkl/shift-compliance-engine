package petition_planned_activity_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
)

func TestPetitionPlannedActivity_ExamTransitionPermission(t *testing.T) {
	tests := []struct {
		name       string
		entity     *PetitionPlannedActivity
		transition petition_models.TransitionID
		user       *domain.UserIdentity
		wantErr    error
	}{
		{
			name: "Transition not registered in MpTransitionTo",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					Type: &petition_entity.PetitionType{Title: "Плановая активность"},
				},
			},
			transition: 9999,
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleAdmin},
			wantErr: &apperrors.TransitionTypeIncorrect{
				Status: petition_models.MpTransitionTitle[9999],
				Type:   "Плановая активность",
			},
		},
		{
			name: "Transition not allowed from current status",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusApproved,
					Status:   &petition_entity.PetitionStatus{Title: "Согласовано"},
					Type:     &petition_entity.PetitionType{Title: "Плановая активность"},
				},
			},
			transition: petition_models.InProgress, // Из Approved нельзя в InProgress
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RolePlan},
			wantErr: &apperrors.TransitionStatusIncorrect{
				Status: "Согласовано",
			},
		},
		{
			name: "User has invalid global role for transition",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusCreated,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет поддержки"},
				},
			},
			transition: petition_models.InProgress, // Разрешено только RoleAdmin и RolePlan
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Admin bypasses local role check",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusCreated,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет поддержки"},
				},
			},
			transition: petition_models.InProgress,
			user:       &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleAdmin},
			wantErr:    nil,
		},
		{
			name: "Operator with RoleOther is denied",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingFeedback,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет информации"},
				},
			},
			transition: petition_models.ProvideFeedback,
			user:       &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleOp},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Local role not allowed for transition",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusInProgress,
					Status:   &petition_entity.PetitionStatus{Title: "В работе"},
					Watchers: []*employee_entity.Employee{{ID: 20}}, // Только наблюдатель
				},
			},
			transition: petition_models.Approve, // MpTransitionLocalRoles требует RolePerformer
			user:       &domain.UserIdentity{ID: 20, RoleID: employee_entity.RolePlan},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Valid transition with matching local role",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID:    petition_entity.StatusInProgress,
					Status:      &petition_entity.PetitionStatus{Title: "В работе"},
					PerformerID: 10,
				},
			},
			transition: petition_models.Approve,
			user:       &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
			wantErr:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entity.ExamTransitionPermission(tt.transition, tt.user)
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestPetitionPlannedActivity_CheckTransitionPermission(t *testing.T) {
	tests := []struct {
		name    string
		entity  *PetitionPlannedActivity
		reqData *petition_dto.TransitionRequest
		wantErr error
	}{
		{
			name: "ExamTransitionPermission fails",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusApproved,
					Status:   &petition_entity.PetitionStatus{Title: "Согласовано"},
					Type:     &petition_entity.PetitionType{Title: "Плановая активность"},
				},
			},
			reqData: &petition_dto.TransitionRequest{
				TransitionID: petition_models.InProgress,
				User:         &domain.UserIdentity{ID: 1, RoleID: employee_entity.RolePlan},
				Comment:      "some comment",
			},
			wantErr: &apperrors.TransitionStatusIncorrect{Status: "Согласовано"},
		},
		{
			name: "Comment is required but empty",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID:    petition_entity.StatusInProgress,
					Status:      &petition_entity.PetitionStatus{Title: "В работе"},
					PerformerID: 10,
				},
			},
			reqData: &petition_dto.TransitionRequest{
				TransitionID: petition_models.WaitFeedback, // MpTransitionCommentRequired == true
				User:         &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				Comment:      "",
			},
			wantErr: &apperrors.TransitionDataIncorrect{Name: "комментарий"},
		},
		{
			name: "Comment is required and provided",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID:    petition_entity.StatusInProgress,
					Status:      &petition_entity.PetitionStatus{Title: "В работе"},
					PerformerID: 10,
				},
			},
			reqData: &petition_dto.TransitionRequest{
				TransitionID: petition_models.WaitFeedback,
				User:         &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				Comment:      "Уточните детали активности",
			},
			wantErr: nil,
		},
		{
			name: "Comment is not required and empty",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					StatusID:    petition_entity.StatusInProgress,
					Status:      &petition_entity.PetitionStatus{Title: "В работе"},
					PerformerID: 10,
				},
			},
			reqData: &petition_dto.TransitionRequest{
				TransitionID: petition_models.Approve, // MpTransitionCommentRequired == false
				User:         &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				Comment:      "",
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entity.CheckTransitionPermission(tt.reqData)
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestPetitionPlannedActivity_SetTransitionParam(t *testing.T) {
	user := &domain.UserIdentity{
		ID:  42,
		FIO: "Новый исполнитель",
	}

	t.Run("Transition InProgress sets Status, Changes, Performer and UpdatedAt", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:        1,
				StatusID:  petition_entity.StatusCreated,
				Performer: &employee_entity.Employee{Fio: "Старый исполнитель"},
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.InProgress,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusInProgress, entity.Petition.StatusID)
		assert.Equal(t, user.ID, entity.Petition.PerformerID)
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 2)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
		assert.Equal(t, petition_entity.PropertyPerformer, entity.Petition.Changes[1].PropertyID)
		assert.Equal(t, "Старый исполнитель", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Новый исполнитель", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Transition InProgress when previous Performer is nil", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:        2,
				StatusID:  petition_entity.StatusCreated,
				Performer: nil, // Исполнитель не был задан
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.InProgress,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusInProgress, entity.Petition.StatusID)
		assert.Equal(t, user.ID, entity.Petition.PerformerID)
		assert.Equal(t, "", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Новый исполнитель", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Transition ReturnInProgress sets Status, Changes, Performer and UpdatedAt", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:        3,
				StatusID:  petition_entity.StatusDeclined,
				Performer: &employee_entity.Employee{Fio: "Предыдущий исполнитель"},
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.ReturnInProgress,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusInProgress, entity.Petition.StatusID)
		assert.Equal(t, user.ID, entity.Petition.PerformerID)
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 2)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
		assert.Equal(t, petition_entity.PropertyPerformer, entity.Petition.Changes[1].PropertyID)
		assert.Equal(t, "Предыдущий исполнитель", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Новый исполнитель", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Transition Cancel sets ClosedAt and StatusCanceled", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:       4,
				StatusID: petition_entity.StatusCreated,
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Cancel,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusCanceled, entity.Petition.StatusID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
	})

	t.Run("Transition Decline sets ClosedAt and StatusDeclined", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:       5,
				StatusID: petition_entity.StatusInProgress,
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Decline,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusDeclined, entity.Petition.StatusID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
	})

	t.Run("Transition Approve sets ClosedAt and StatusApproved", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:       6,
				StatusID: petition_entity.StatusInProgress,
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Approve,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusApproved, entity.Petition.StatusID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 1)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
	})

	t.Run("Transition Delay updates status without special setter", func(t *testing.T) {
		entity := &PetitionPlannedActivity{
			Petition: &petition_entity.Petition{
				ID:       7,
				StatusID: petition_entity.StatusInProgress,
			},
		}

		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Delay,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusDelayed, entity.Petition.StatusID)
		assert.True(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 1)
	})
}

func TestPetitionPlannedActivity_CheckActionPermission(t *testing.T) {
	t.Run("Action not in MpAction", func(t *testing.T) {
		entity := &PetitionPlannedActivity{Petition: &petition_entity.Petition{}}
		user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

		// EditShift отсутствует в MpAction плановой активности
		err := entity.CheckActionPermission(petition_models.EditShift, user)
		assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Action EditPerformer", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionPlannedActivity
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: valid status, RolePlan and RoleAuthor",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						AuthorID: 10,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				wantErr: nil,
			},
			{
				name: "Fail: invalid status",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusApproved,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: invalid global role",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: invalid local role (Watcher only)",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						Watchers: []*employee_entity.Employee{{ID: 10}},
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.EditPerformer, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})

	t.Run("Action AddComment", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionPlannedActivity
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: open petition and regular status",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
				wantErr: nil,
			},
			{
				name: "Fail: closed petition",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusCanceled,
					},
				},
				user:    &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionResolutionClosed{},
			},
			{
				name: "Fail: StatusWaitingFeedback",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingFeedback,
					},
				},
				user:    &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.AddComment, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})

	t.Run("Action AddWatcher", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionPlannedActivity
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: regular status, RolePlan, RoleOther",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: employee_entity.RolePlan},
				wantErr: nil,
			},
			{
				name: "Fail: StatusProvidedFeedback is forbidden",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusProvidedFeedback,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden global role (not in globalRoleList)",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: 999}, // Роли 999 нет в globalRoleList
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: invalid local role (Approver only)",
				entity: &PetitionPlannedActivity{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusInProgress,
						Approvers: []*employee_entity.Employee{{ID: 15}},
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.AddWatcher, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})
}

func TestPetitionPlannedActivity_CheckAction_UnknownAction(t *testing.T) {
	entity := &PetitionPlannedActivity{}
	user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

	// Вызываем напрямую приватный метод с несуществующим действием (-1)
	err := entity.checkAction(-1, user)
	assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
}
