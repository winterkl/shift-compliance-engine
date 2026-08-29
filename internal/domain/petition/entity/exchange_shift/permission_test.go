package petition_exchange_shift_entity

import (
	"fmt"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

func TestPetitionExchangeShift_ExamTransitionPermission(t *testing.T) {
	tests := []struct {
		name       string
		entity     *PetitionExchangeShift
		transition petition_models.TransitionID
		user       *domain.UserIdentity
		wantErr    error
	}{
		{
			name: "Transition not in MpTransitionTo",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					Type: &petition_entity.PetitionType{Title: "Обмен сменами"},
				},
			},
			transition: petition_models.InProgress, // Для обмена сменами InProgress не зарегистрирован
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleAdmin},
			wantErr: &apperrors.TransitionTypeIncorrect{
				Status: petition_models.MpTransitionTitle[petition_models.InProgress],
				Type:   "Обмен сменами",
			},
		},
		{
			name: "Transition not allowed from current status",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingExchange,
					Status:   &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
					Type:     &petition_entity.PetitionType{Title: "Обмен сменами"},
				},
			},
			transition: petition_models.Approve, // Approve разрешен только из StatusWaitingBossApprove
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleAdmin},
			wantErr: &apperrors.TransitionStatusIncorrect{
				Status: "Ожидает обмена",
			},
		},
		{
			name: "Global role not allowed",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingBossApprove,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет согласования"},
				},
			},
			transition: petition_models.Approve, // Разрешено только RoleAdmin, RoleSv, RoleRg
			user:       &domain.UserIdentity{ID: 1, RoleID: employee_entity.RoleOp},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Admin bypasses local role check",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingBossApprove,
					Status:   &petition_entity.PetitionStatus{Title: "Ждет согласования"},
				},
			},
			transition: petition_models.Approve,
			user:       &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleAdmin},
			wantErr:    nil,
		},
		{
			name: "RoleOp with RoleOther is denied",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingExchange,
					Status:   &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
				},
				OperatorID: 55,
			},
			transition: petition_models.Cancel,
			user:       &domain.UserIdentity{ID: 999, RoleID: employee_entity.RoleOp},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Local role not allowed for transition (Approver only for Cancel)",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID:  petition_entity.StatusWaitingExchange,
					Status:    &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
					AuthorID:  99,
					Approvers: []*employee_entity.Employee{{ID: 20}}, // Только согласующий
				},
			},
			transition: petition_models.Cancel, // MpTransitionLocalRoles[Cancel] требует Author или Other
			user:       &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleSv},
			wantErr:    &apperrors.PetitionAccessDenied{},
		},
		{
			name: "Valid transition Cancel by Author",
			entity: &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					StatusID: petition_entity.StatusWaitingExchange,
					Status:   &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
					AuthorID: 10,
				},
			},
			transition: petition_models.Cancel,
			user:       &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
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

func TestPetitionExchangeShift_CheckTransitionPermission(t *testing.T) {
	entity := &PetitionExchangeShift{
		Petition: &petition_entity.Petition{
			StatusID: petition_entity.StatusWaitingExchange,
			AuthorID: 10,
		},
	}

	req := &petition_dto.TransitionRequest{
		TransitionID: petition_models.Cancel,
		User:         &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
		Comment:      "",
	}

	err := entity.CheckTransitionPermission(req)
	assert.Nil(t, err)
}

func TestPetitionExchangeShift_SetTransitionParam(t *testing.T) {
	t.Run("Cancel transition sets ClosedAt and changes status", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       1,
				StatusID: petition_entity.StatusWaitingExchange,
			},
		}

		user := &domain.UserIdentity{ID: 10, FIO: "Автор"}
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

	t.Run("Approve transition sets Performer, ClosedAt and changes status", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       2,
				StatusID: petition_entity.StatusWaitingBossApprove,
				Performer: &employee_entity.Employee{
					Fio: "Предыдущий",
				},
			},
		}

		user := &domain.UserIdentity{ID: 20, FIO: "Руководитель"}
		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Approve,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusApproved, entity.Petition.StatusID)
		assert.Equal(t, user.ID, entity.Petition.PerformerID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())

		// Проверяем 2 изменения: статус и исполнитель
		assert.Len(t, entity.Petition.Changes, 2)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
		assert.Equal(t, petition_entity.PropertyPerformer, entity.Petition.Changes[1].PropertyID)
		assert.Equal(t, "Предыдущий", entity.Petition.Changes[1].ValueFrom)
		assert.Equal(t, "Руководитель", entity.Petition.Changes[1].ValueTo)
	})

	t.Run("Decline transition sets Performer, ClosedAt and changes status", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ID:       3,
				StatusID: petition_entity.StatusWaitingBossApprove,
			},
		}

		user := &domain.UserIdentity{ID: 20, FIO: "Руководитель"}
		req := &petition_dto.TransitionRequest{
			TransitionID: petition_models.Decline,
			User:         user,
		}

		entity.SetTransitionParam(req)

		assert.Equal(t, petition_entity.StatusDeclined, entity.Petition.StatusID)
		assert.Equal(t, user.ID, entity.Petition.PerformerID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.Len(t, entity.Petition.Changes, 2)
	})
}

func TestPetitionExchangeShift_CheckActionPermission(t *testing.T) {
	t.Run("Action not in MpAction", func(t *testing.T) {
		entity := &PetitionExchangeShift{Petition: &petition_entity.Petition{}}
		user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

		// EditPerformer не разрешен в обмене сменами
		err := entity.CheckActionPermission(petition_models.EditPerformer, user)
		assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
	})

	t.Run("Action AddComment", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionExchangeShift
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: Operator and Author in open petition",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 10,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: nil,
			},
			{
				name: "Success: Non-operator (RoleSv) with RoleOther",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 99, // Пользователь не автор, получает RoleOther
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleSv},
				wantErr: nil,
			},
			{
				name: "Fail: Petition is closed",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusApproved,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionResolutionClosed{},
			},
			{
				name: "Fail: Invalid status (e.g. StatusCreated)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusCreated,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: Invalid global role (RolePlan is not in globalRoleList)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 10,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RolePlan}, // RolePlan запрещен
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: Operator with RoleOther (not author/participant)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 99,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: Non-operator with forbidden local role (Approver only hits final return)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusWaitingExchange,
						AuthorID:  99,
						Approvers: []*employee_entity.Employee{{ID: 10}}, // Только согласующий
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleSv},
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

	t.Run("Action Participate", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionExchangeShift
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: Operator with RoleOther in StatusWaitingExchange",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 10,
					},
				},
				user:    &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleOp},
				wantErr: nil,
			},
			{
				name: "Fail: Author cannot participate in own petition",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
						AuthorID: 10,
					},
				},
				user:    &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: Invalid status (e.g. StatusWaitingBossApprove)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingBossApprove,
					},
				},
				user:    &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: Non-operator role (e.g. RoleAdmin)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingExchange,
					},
				},
				user:    &domain.UserIdentity{ID: 20, RoleID: employee_entity.RoleAdmin},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := tt.entity.CheckActionPermission(petition_models.Participate, tt.user)
				assert.Equal(t, tt.wantErr, err)
			})
		}
	})

	t.Run("Action ScheduleWork", func(t *testing.T) {
		tests := []struct {
			name    string
			entity  *PetitionExchangeShift
			user    *domain.UserIdentity
			wantErr error
		}{
			{
				name: "Success: RoleRg in StatusWaitingBossApprove",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingBossApprove,
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleRg},
				wantErr: nil,
			},
			{
				name: "Fail: invalid status (e.g. StatusCreated)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusCreated, // Нет в statusFromList
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleRg},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden global role (RoleOp is not allowed)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID: petition_entity.StatusWaitingBossApprove,
					},
				},
				user:    &domain.UserIdentity{ID: 30, RoleID: employee_entity.RoleOp},
				wantErr: &apperrors.PetitionAccessDenied{},
			},
			{
				name: "Fail: forbidden local role (Approver only hits final return)",
				entity: &PetitionExchangeShift{
					Petition: &petition_entity.Petition{
						StatusID:  petition_entity.StatusWaitingBossApprove,
						Approvers: []*employee_entity.Employee{{ID: 30}}, // Пользователь является только согласующим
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
}

func TestPetitionExchangeShift_MpParamParticipateApproveSetter(t *testing.T) {
	acceptedEmployee := &employee_entity.Employee{ID: 200, Fio: "Откликнувшийся"}
	acceptedShift := &schedule_entity.ScheduleShift{
		Employee: acceptedEmployee,
	}

	systemEmployee := &employee_entity.Employee{
		ID:  999,
		Fio: "Системный робот",
	}

	user := &domain.UserIdentity{
		ID:  10,
		FIO: "Инициатор",
	}

	t.Run("setParticipateApprove", func(t *testing.T) {
		participant := &PetitionExchangeParticipants{ID: 1, StatusID: WaitExchangeStatus}
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				Status: &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				participant,
				{StatusID: AcceptedExchangeStatus, ScheduleShift: acceptedShift},
			},
		}

		setter, ok := MpParamParticipateApproveSetter[petition_entity.StatusApproved]
		assert.True(t, ok)

		setter(entity, participant, systemEmployee, user)

		// 1. Статус заявки Approved
		assert.Equal(t, petition_entity.StatusApproved, entity.Petition.StatusID)
		assert.Equal(t, systemEmployee.ID, entity.Petition.PerformerID)
		assert.False(t, entity.Petition.ClosedAt.IsZero())
		assert.False(t, entity.Petition.UpdatedAt.IsZero())

		// 2. Статус отклика стал AcceptedExchangeStatus
		assert.Equal(t, AcceptedExchangeStatus, participant.StatusID)

		// 3. Зафиксированы 3 изменения (Performer, Status, Participants)
		assert.Len(t, entity.Petition.Changes, 3)
		assert.Equal(t, petition_entity.PropertyPerformer, entity.Petition.Changes[0].PropertyID)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[1].PropertyID)
		assert.Equal(t, petition_entity.PropertyParticipants, entity.Petition.Changes[2].PropertyID)

		expectedChangeTitle := fmt.Sprintf(MpChangeToTitleByParticipateStatus[AcceptedExchangeStatus], acceptedEmployee.Fio)
		assert.Equal(t, expectedChangeTitle, entity.Petition.Changes[2].ValueTo)
	})

	t.Run("setParticipateWaitingBossApprove", func(t *testing.T) {
		participant := &PetitionExchangeParticipants{ID: 2, StatusID: WaitExchangeStatus}
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				Status: &petition_entity.PetitionStatus{Title: "Ожидает обмена"},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				participant,
				{StatusID: AcceptedExchangeStatus, ScheduleShift: acceptedShift},
			},
		}

		setter, ok := MpParamParticipateApproveSetter[petition_entity.StatusWaitingBossApprove]
		assert.True(t, ok)

		setter(entity, participant, systemEmployee, user)

		// 1. Статус заявки WaitingBossApprove
		assert.Equal(t, petition_entity.StatusWaitingBossApprove, entity.Petition.StatusID)
		assert.True(t, entity.Petition.ClosedAt.IsZero()) // Не закрыта
		assert.False(t, entity.Petition.UpdatedAt.IsZero())

		// 2. Статус отклика стал AcceptedExchangeStatus
		assert.Equal(t, AcceptedExchangeStatus, participant.StatusID)

		// 3. Зафиксированы 2 изменения (Status, Participants)
		assert.Len(t, entity.Petition.Changes, 2)
		assert.Equal(t, petition_entity.PropertyStatus, entity.Petition.Changes[0].PropertyID)
		assert.Equal(t, petition_entity.PropertyParticipants, entity.Petition.Changes[1].PropertyID)
	})
}

func TestPetitionExchangeShift_CheckAction_UnknownAction(t *testing.T) {
	entity := &PetitionExchangeShift{}
	user := &domain.UserIdentity{RoleID: employee_entity.RoleAdmin}

	// Вызываем напрямую приватный метод с несуществующим действием (-1)
	err := entity.checkAction(-1, user)
	assert.Equal(t, &apperrors.PetitionAccessDenied{}, err)
}
