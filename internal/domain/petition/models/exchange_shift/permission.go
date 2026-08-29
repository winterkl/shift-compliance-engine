package petition_exchange_shift_models

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
)

// MpTransitionFrom :: Мапа статусов из которых можно перейти
var MpTransitionFrom = map[petition_models.TransitionID][]petition_entity.StatusID{
	petition_models.Cancel: {
		petition_entity.StatusWaitingExchange,
	},
	petition_models.Decline: {
		petition_entity.StatusWaitingBossApprove,
	},
	petition_models.Approve: {
		petition_entity.StatusWaitingBossApprove,
	},
}

// MpTransitionTo :: Мапа статусов в которые можно перейти
var MpTransitionTo = map[petition_models.TransitionID]petition_entity.StatusID{
	petition_models.Cancel:  petition_entity.StatusCanceled,
	petition_models.Decline: petition_entity.StatusDeclined,
	petition_models.Approve: petition_entity.StatusApproved,
}

// MpTransitionLocalRoles :: Мапа локальных ролей в заявке для перехода
var MpTransitionLocalRoles = map[petition_models.TransitionID][]petition_entity.LocalRoleID{
	petition_models.Cancel: {
		petition_entity.RoleAuthor,
		petition_entity.RoleOther,
	},
	petition_models.Decline: {
		petition_entity.RoleOther,
	},
	petition_models.Approve: {
		petition_entity.RoleOther,
	},
}

// MpTransitionGlobalRoles :: Мапа системных ролей в заявке для перехода
var MpTransitionGlobalRoles = map[petition_models.TransitionID][]int{
	petition_models.Cancel: {
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
		employee_entity.RoleRg,
		employee_entity.RoleSv,
		employee_entity.RoleOp,
	},
	petition_models.Decline: {
		employee_entity.RoleAdmin,
		employee_entity.RoleSv,
		employee_entity.RoleRg,
	},
	petition_models.Approve: {
		employee_entity.RoleAdmin,
		employee_entity.RoleSv,
		employee_entity.RoleRg,
	},
}

// MpTransitionCommentRequired :: Мапа обязательный ли комментарий для перехода
var MpTransitionCommentRequired = map[petition_models.TransitionID]bool{
	petition_models.Cancel:  false,
	petition_models.Decline: false,
	petition_models.Approve: false,
}

// MpAction :: Мапа разрешённых действий с заявкой
var MpAction = map[petition_models.ActionID]struct{}{
	petition_models.AddComment:   {},
	petition_models.Participate:  {},
	petition_models.ScheduleWork: {},
}
