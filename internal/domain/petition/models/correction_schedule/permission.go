package petition_correction_schedule_models

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
)

// MpTransitionFrom :: Мапа статусов из которых можно перейти
var MpTransitionFrom = map[petition_models.TransitionID][]petition_entity.StatusID{
	petition_models.InProgress: {
		petition_entity.StatusCreated,
		petition_entity.StatusDelayed,
		petition_entity.StatusProvidedFeedback,
	},
	petition_models.ReturnInProgress: {
		petition_entity.StatusDeclined,
		petition_entity.StatusCanceled,
	},
	petition_models.Delay: {
		petition_entity.StatusInProgress,
	},
	petition_models.Cancel: {
		petition_entity.StatusCreated,
		petition_entity.StatusWaitingFeedback,
		petition_entity.StatusProvidedFeedback,
		petition_entity.StatusWaitingBossApprove,
		petition_entity.StatusDelayed,
		petition_entity.StatusInProgress,
	},
	petition_models.Decline: {
		petition_entity.StatusInProgress,
	},
	petition_models.WaitFeedback: {
		petition_entity.StatusInProgress,
	},
	petition_models.ProvideFeedback: {
		petition_entity.StatusWaitingFeedback,
	},
	petition_models.WaitBossApprove: {
		petition_entity.StatusInProgress,
	},
	petition_models.BossApprove: {
		petition_entity.StatusWaitingBossApprove,
	},
	petition_models.BossDecline: {
		petition_entity.StatusWaitingBossApprove,
	},
	petition_models.Approve: {
		petition_entity.StatusInProgress,
	},
	petition_models.SchedulerDecline: {
		petition_entity.StatusWaitingBossApprove,
	},
}

// MpTransitionTo :: Мапа статусов в которые можно перейти
var MpTransitionTo = map[petition_models.TransitionID]petition_entity.StatusID{
	petition_models.InProgress:       petition_entity.StatusInProgress,
	petition_models.ReturnInProgress: petition_entity.StatusInProgress,
	petition_models.Delay:            petition_entity.StatusDelayed,
	petition_models.Cancel:           petition_entity.StatusCanceled,
	petition_models.Decline:          petition_entity.StatusDeclined,
	petition_models.WaitFeedback:     petition_entity.StatusWaitingFeedback,
	petition_models.ProvideFeedback:  petition_entity.StatusProvidedFeedback,
	petition_models.WaitBossApprove:  petition_entity.StatusWaitingBossApprove,
	petition_models.BossApprove:      petition_entity.StatusCreated,
	petition_models.BossDecline:      petition_entity.StatusDeclined,
	petition_models.Approve:          petition_entity.StatusApproved,
	petition_models.SchedulerDecline: petition_entity.StatusCreated,
}

// MpTransitionLocalRoles :: Мапа локальных ролей в заявке для перехода
var MpTransitionLocalRoles = map[petition_models.TransitionID][]petition_entity.LocalRoleID{
	petition_models.InProgress: {
		petition_entity.RoleOther,
		petition_entity.RolePerformer,
		petition_entity.RoleAuthor,
	},
	petition_models.ReturnInProgress: {
		petition_entity.RoleOther,
	},
	petition_models.Delay: {
		petition_entity.RolePerformer,
	},
	petition_models.Cancel: {
		petition_entity.RoleAuthor,
		petition_entity.RolePerformer,
		petition_entity.RoleOperator,
	},
	petition_models.Decline: {
		petition_entity.RolePerformer,
		petition_entity.RoleOther,
	},
	petition_models.WaitFeedback: {
		petition_entity.RolePerformer,
	},
	petition_models.ProvideFeedback: {
		petition_entity.RoleOperator,
		petition_entity.RoleAuthor,
		petition_entity.RoleOther,
	},
	petition_models.WaitBossApprove: {
		petition_entity.RolePerformer,
	},
	petition_models.BossApprove: {
		petition_entity.RoleApprover,
		petition_entity.RoleOther,
	},
	petition_models.BossDecline: {
		petition_entity.RoleApprover,
		petition_entity.RoleOther,
	},
	petition_models.Approve: {
		petition_entity.RolePerformer,
	},
	petition_models.SchedulerDecline: {
		petition_entity.RolePerformer,
		petition_entity.RoleApprover,
		petition_entity.RoleOther,
	},
}

// MpTransitionGlobalRoles :: Мапа системных ролей в заявке для перехода
var MpTransitionGlobalRoles = map[petition_models.TransitionID][]int{
	petition_models.InProgress: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.ReturnInProgress: {
		employee_entity.RoleAdmin,
	},
	petition_models.Delay: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.Cancel: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
		employee_entity.RoleRg,
		employee_entity.RoleSv,
		employee_entity.RoleOp,
	},
	petition_models.Decline: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.WaitFeedback: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.ProvideFeedback: {
		employee_entity.RoleAdmin,
		employee_entity.RoleRg,
		employee_entity.RoleSv,
		employee_entity.RoleOp,
	},
	petition_models.WaitBossApprove: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.BossApprove: {
		employee_entity.RoleAdmin,
		employee_entity.RoleRg,
	},
	petition_models.BossDecline: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
		employee_entity.RoleRg,
		employee_entity.RoleSv,
	},
	petition_models.Approve: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
	petition_models.SchedulerDecline: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	},
}

// MpTransitionCommentRequired :: Мапа обязательный ли комментарий для перехода
var MpTransitionCommentRequired = map[petition_models.TransitionID]bool{
	petition_models.InProgress:       false,
	petition_models.ReturnInProgress: false,
	petition_models.Delay:            false,
	petition_models.Cancel:           false,
	petition_models.Decline:          false,
	petition_models.WaitFeedback:     true,
	petition_models.ProvideFeedback:  true,
	petition_models.WaitBossApprove:  false,
	petition_models.BossApprove:      true,
	petition_models.BossDecline:      false,
	petition_models.Approve:          false,
	petition_models.SchedulerDecline: true,
}

// MpAction :: Мапа разрешённых действий с заявкой
var MpAction = map[petition_models.ActionID]struct{}{
	petition_models.EditPerformer:  {},
	petition_models.AddComment:     {},
	petition_models.AddWatcher:     {},
	petition_models.EditShift:      {},
	petition_models.ScheduleWork:   {},
	petition_models.EmployeeEditor: {},
}
