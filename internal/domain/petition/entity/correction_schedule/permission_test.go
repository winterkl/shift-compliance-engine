package petition_correction_schedule_entity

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

func TestPetitionCorrectionSchedule_ExamTransitionPermission(t *testing.T) {
	tests := []struct {
		name       string
		entity     *PetitionCorrectionSchedule
		transition petition_models.TransitionID
		user       *domain.UserIdentity
		wantErr    error
	}{
		{
			name: "Transition does not exist in MpTransitionTo",
			entity: &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					Type: &petition_entity.PetitionType{Title: "Коррекция графика"},
				},
			},
			transition: 9999, // несуществующий переход
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleAdmin},
			wantErr: &apperrors.TransitionTypeIncorrect{
				Status: petition_models.MpTransitionTitle[9999],
				Type:   "Коррекция графика",
			},
		},
		{
			name: "Transition not allowed from current status",
			entity: &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusApproved, // Из согласованного нельзя в InProgress
					Status:   &petition_entity.PetitionStatus{Title: "Согласовано"},
					Type:     &petition_entity.PetitionType{Title: "Коррекция графика"},
				},
			},
			transition: petition_models.InProgress,
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RolePlan},
			wantErr: &apperrors.TransitionStatusIncorrect{
				Status: "Согласовано",
			},
		},
		{
			name: "User has invalid global role for transition",
			entity: &PetitionCorrectionSchedule{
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
			entity: &PetitionCorrectionSchedule{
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
			name: "Operator without local roles (RoleOther) is denied",
			entity: &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingFeedback,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет информации"},
				},
				OperatorID: 55,
			},
			transition: petition_models.ProvideFeedback,
			user:       &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleOp}, // Не автор и не оператор заявки
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Local role not allowed for transition",
			entity: &PetitionCorrectionSchedule{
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
			name: "Valid transition with matching local and global role",
			entity: &PetitionCorrectionSchedule{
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

func TestPetitionCorrectionSchedule_CheckTransitionPermission(t *testing.T) {
	tests := []struct {
		name    string
		entity  *PetitionCorrectionSchedule
		reqData *petition_dto.TransitionRequest
		wantErr error
	}{
		{
			name: "ExamTransitionPermission fails",
			entity: &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusApproved,
					Status:   &petition_entity.PetitionStatus{Title: "Согласовано"},
					Type:     &petition_entity.PetitionType{Title: "Коррекция графика"},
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
			entity: &PetitionCorrectionSchedule{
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
			entity: &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					StatusID:    petition_entity.StatusInProgress,
					Status:      &petition_entity.PetitionStatus{Title: "В работе"},
					PerformerID: 10,
				},
			},
			reqData: &petition_dto.TransitionRequest{
				TransitionID: petition_models.WaitFeedback,
				User:         &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				Comment:      "Уточните детали смены",
			},
			wantErr: nil,
		},
		{
			name: "Comment is not required and empty",
			entity: &PetitionCorrectionSchedule{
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

func TestPetitionCorrectionSchedule_SetTransitionParam(t *testing.T) {
	user := &domain.UserIdentity{
		ID:  42,
		FIO: "Петров П.П.",
	}

	t.Run("Transition InProgress sets Status, Changes, Performer and UpdatedAt", func(t *testing.T) {
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:        1,
				StatusID:  petition_entity.StatusCreated,
				Performer: &employee_entity.Employee{Fio: "Иванов И.И."},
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
		assert.Equal(t, "Иванов И.И.", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Петров П.П.", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Transition ReturnInProgress sets Status, Changes, Performer and UpdatedAt", func(t *testing.T) {
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:        2,
				StatusID:  petition_entity.StatusDeclined,
				Performer: &employee_entity.Employee{Fio: "Сидоров С.С."},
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
		assert.Equal(t, "Сидоров С.С.", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Петров П.П.", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Transition Cancel sets ClosedAt and StatusCanceled", func(t *testing.T) {
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:       3,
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
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:       4,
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
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:       5,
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
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:       6,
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

	t.Run("Transition InProgress when previous Performer is nil", func(t *testing.T) {
		entity := &PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{
				ID:        10,
				StatusID:  petition_entity.StatusCreated,
				Performer: nil, // Исполнителя еще не было (ValueFrom будет пустым)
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
		assert.Equal(t, "Петров П.П.", entity.Petition.Changes[1].ValueTo)
	})
}

func TestPetitionCorrectionSchedule_CheckActionPermission(t *testing.T) {
	t.Run("Action not in MpAction", func(t *testing.T) {
		entity := &PetitionCorrectionSchedule{Petition: &petition_entity.Petition{}}
		user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

		// Participate нет в MpAction
		err := entity.CheckActionPermission(petition_models.Participate, user)
		assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Action EditPerformer", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: valid status, RolePlan and RoleAuthor",
				entity: &PetitionCorrectionSchedule{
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
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusApproved,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: invalid global role",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden local role (Approver only hits final return)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusInProgress,
						AuthorID:  99,
						Approvers: []*employee_entity.Employee{{ID: 10}}, // Пользователь является только согласующим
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
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: open petition and regular status",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
					},
				},
				user:    &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
				wantErr: nil,
			},
			{
				name: "Fail: closed petition",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusApproved,
					},
				},
				user:    &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionResolutionClosed{},
			},
			{
				name: "Fail: StatusWaitingFeedback",
				entity: &PetitionCorrectionSchedule{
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
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: regular status, RolePlan, RoleAuthor",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						AuthorID: 15,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: employee_entity.RolePlan},
				wantErr: nil,
			},
			{
				name: "Fail: StatusProvidedFeedback is forbidden",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusProvidedFeedback,
						AuthorID: 15,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden global role (not in globalRoleList)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						AuthorID: 15,
					},
				},
				user:    &domain.UserIdentity{ID: 15, RoleID: 999}, // Роли 999 нет в globalRoleList
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden local role (Approver only)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusInProgress,
						AuthorID:  99,
						Approvers: []*employee_entity.Employee{{ID: 15}}, // Только согласующий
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

	t.Run("Action EditShift", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: open, RolePlan, performer",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 25,
					},
				},
				user:    &domain.UserIdentity{ID: 25, RoleID: employee_entity.RolePlan},
				wantErr: nil,
			},
			{
				name: "Fail: forbidden global role (e.g. RoleOp)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 25,
					},
				},
				user:    &domain.UserIdentity{ID: 25, RoleID: employee_entity.RoleOp}, // Роли RoleOp нет в globalRoleList
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: user is not performer",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 25,
					},
				},
				user:    &domain.UserIdentity{ID: 99, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: petition is closed",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusCanceled,
					},
				},
				user:    &domain.UserIdentity{ID: 25, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionResolutionClosed{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.EditShift, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})

	t.Run("Action ScheduleWork", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: valid status, RoleRg, RoleAuthor",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						AuthorID: 30,
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleRg},
				wantErr: nil,
			},
			{
				name: "Fail: invalid status (StatusCreated is not allowed for ScheduleWork)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusCreated, // Нет в statusFromList
						AuthorID: 30,
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleRg},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: invalid global role (e.g. RoleOp)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusInProgress,
						AuthorID: 30,
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden local role (Approver only hits final return)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusInProgress,
						AuthorID:  99,
						Approvers: []*employee_entity.Employee{{ID: 30}}, // Только согласующий
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleRg},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.ScheduleWork, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})

	t.Run("Action EmployeeEditor", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionCorrectionSchedule
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: valid status, RolePlan, RolePerformer",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 40,
					},
				},
				user:    &domain.UserIdentity{ID: 40, RoleID: employee_entity.RolePlan},
				wantErr: nil,
			},
			{
				name: "Fail: forbidden status (e.g. StatusCreated)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusCreated, // Нет в statusFromList
						PerformerID: 40,
					},
				},
				user:    &domain.UserIdentity{ID: 40, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden global role (e.g. RoleOp)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 40,
					},
				},
				user:    &domain.UserIdentity{ID: 40, RoleID: employee_entity.RoleOp}, // Нет в globalRoleList
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden local role (RoleOther, only Author and Performer allowed)",
				entity: &PetitionCorrectionSchedule{
					Petition: &petition_entity.Petition{
						StatusID:    petition_entity.StatusInProgress,
						PerformerID: 99, // Пользователь не автор и не исполнитель
					},
				},
				user:    &domain.UserIdentity{ID: 40, RoleID: employee_entity.RolePlan},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.EmployeeEditor, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})
}

func TestPetitionCorrectionSchedule_CheckAction_UnknownAction(t *testing.T) {
	entity := &PetitionCorrectionSchedule{}
	user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

	// Вызываем приватный метод напрямую с несуществующим действием
	err := entity.checkAction(-1, user)
	assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
}
