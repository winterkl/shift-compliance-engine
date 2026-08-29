package petition_planned_activity_entity

import (
	"slices"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_planned_activity_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity"
	slice_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/slice"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

// Методы перехода (Transition)

// CheckTransitionPermission :: Проверка разрешений для перехода
func (e *PetitionPlannedActivity) CheckTransitionPermission(reqData *petition_dto.TransitionRequest) error {

	// Проверяем обязательные правила
	if err := e.ExamTransitionPermission(reqData.TransitionID, reqData.User); err != nil {
		return err
	}

	// Проверяем обязательный ли комментарий для перехода
	if petition_planned_activity_models.MpTransitionCommentRequired[reqData.TransitionID] && reqData.Comment == "" {
		return &apperrors.TransitionDataIncorrect{Name: "комментарий"}
	}

	return nil
}

func (e *PetitionPlannedActivity) ExamTransitionPermission(transition petition_models.TransitionID, user *domain.UserIdentity) error {

	// Проверяем можно ли переходить в этот статус
	_, ok := petition_planned_activity_models.MpTransitionTo[transition]
	if !ok {
		return &apperrors.TransitionTypeIncorrect{Status: petition_models.MpTransitionTitle[transition], Type: e.Petition.Type.Title}
	}

	// Проверяем можно ли переходить из текущего статуса в новый
	if !slices.Contains(petition_planned_activity_models.MpTransitionFrom[transition], e.Petition.StatusID) {
		return &apperrors.TransitionStatusIncorrect{Status: e.Petition.Status.Title}
	}

	// Проверяем можно ли сотруднику совершить действие с его текущей системной ролью
	if !slices.Contains(petition_planned_activity_models.MpTransitionGlobalRoles[transition], user.RoleID) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Если сотрудник в системе значится администратором, то не проверяем локальную роль
	if user.RoleID == employee_entity.RoleAdmin {
		return nil
	}

	// Получаем локальные роли оператора в заявке
	localRoleList := e.getEmployeeLocalRoleList(user.ID)

	// Если оператор не имеет локальной роли(является другим) и в системе значится оператором, то запрещаем действие
	if localRoleList.Contains(petition_entity.RoleOther) && user.RoleID == employee_entity.RoleOp {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем можно ли сотруднику перейти в статус с его текущей локальной ролью в заявке
	if !slice_utils.ContainsSliceElem(
		localRoleList,
		petition_planned_activity_models.MpTransitionLocalRoles[transition]) {
		return &apperrors.PetitionAccessDenied{}
	}

	return nil
}

// SetTransitionParam :: Установка параметров после перехода
func (e *PetitionPlannedActivity) SetTransitionParam(reqData *petition_dto.TransitionRequest) {
	// Меняем статус заявки
	statusID := petition_planned_activity_models.MpTransitionTo[reqData.TransitionID]
	// Добавляем изменение в заявку
	e.Petition.AddChange(
		reqData.User.ID,
		petition_entity.PropertyStatus,
		petition_entity.MpStatusTitle[e.Petition.StatusID],
		petition_entity.MpStatusTitle[statusID])
	e.Petition.StatusID = statusID
	// Меняем время обновления заявки
	e.Petition.UpdatedAt = time_utils.NowTimeUTC()

	// Устанавливаем уникальные параметры для перехода, если они есть
	setter, ok := mpParamSetter[reqData.TransitionID]
	if ok {
		setter(e, reqData.User)
	}
}

type paramSetter func(e *PetitionPlannedActivity, user *domain.UserIdentity)

var mpParamSetter = map[petition_models.TransitionID]paramSetter{
	petition_models.InProgress:       (*PetitionPlannedActivity).setInProgressParam,
	petition_models.ReturnInProgress: (*PetitionPlannedActivity).setReturnInProgressParam,
	petition_models.Cancel:           (*PetitionPlannedActivity).setCancelParam,
	petition_models.Decline:          (*PetitionPlannedActivity).setDeclineParam,
	petition_models.Approve:          (*PetitionPlannedActivity).setApproveParam,
}

func (e *PetitionPlannedActivity) setInProgressParam(user *domain.UserIdentity) {
	var performer string
	if e.Petition.Performer != nil {
		performer = e.Petition.Performer.Fio
	}
	// Добавляем изменение в заявку
	e.Petition.AddChange(
		user.ID,
		petition_entity.PropertyPerformer,
		performer,
		user.FIO)

	e.Petition.PerformerID = user.ID
}

func (e *PetitionPlannedActivity) setReturnInProgressParam(user *domain.UserIdentity) {
	var performer string
	if e.Petition.Performer != nil {
		performer = e.Petition.Performer.Fio
	}
	// Добавляем изменение в заявку
	e.Petition.AddChange(
		user.ID,
		petition_entity.PropertyPerformer,
		performer,
		user.FIO)

	e.Petition.PerformerID = user.ID
}

func (e *PetitionPlannedActivity) setCancelParam(user *domain.UserIdentity) {
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

func (e *PetitionPlannedActivity) setDeclineParam(user *domain.UserIdentity) {
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

func (e *PetitionPlannedActivity) setApproveParam(user *domain.UserIdentity) {
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

// Методы действий (Action)

// CheckActionPermission :: Проверка разрешений для действия
func (e *PetitionPlannedActivity) CheckActionPermission(action petition_models.ActionID, user *domain.UserIdentity) error {

	// Проверяем разрешено ли действие с этой заявкой
	_, ok := petition_planned_activity_models.MpAction[action]
	if !ok {
		return &apperrors.PetitionAccessDenied{}
	}

	// Вызываем проверку
	if err := e.checkAction(action, user); err != nil {
		return err
	}

	return nil
}

type permissionChecker func(e *PetitionPlannedActivity, user *domain.UserIdentity) error

var mpPermissionChecker = map[petition_models.ActionID]permissionChecker{
	petition_models.EditPerformer: (*PetitionPlannedActivity).checkEditPerformer,
	petition_models.AddComment:    (*PetitionPlannedActivity).checkAddComment,
	petition_models.AddWatcher:    (*PetitionPlannedActivity).checkAddWatcher,
}

func (e *PetitionPlannedActivity) checkAction(action petition_models.ActionID, user *domain.UserIdentity) error {
	checker, ok := mpPermissionChecker[action]
	if !ok {
		return &apperrors.PetitionAccessDenied{}
	}

	return checker(e, user)
}

func (e *PetitionPlannedActivity) checkEditPerformer(user *domain.UserIdentity) error {
	// Устанавливаем разрешённые статуса и глобальные роли
	statusFromList := []petition_entity.StatusID{
		petition_entity.StatusInProgress,
		petition_entity.StatusProvidedFeedback,
		petition_entity.StatusWaitingFeedback,
		petition_entity.StatusWaitingBossApprove,
		petition_entity.StatusDelayed,
		petition_entity.StatusCreated,
	}
	globalRoleList := []int{
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
	}

	// Проверяем разрешено ли действие в этом статусе заявки
	if !slices.Contains(statusFromList, e.Petition.StatusID) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем разрешено ли действие с системной ролью сотрудника
	if !slices.Contains(globalRoleList, user.RoleID) {
		return &apperrors.PetitionAccessDenied{}
	}

	localRoleList := e.getEmployeeLocalRoleList(user.ID)

	// Проверяем разрешено ли действие с локальной ролью сотрудника в заявке
	if localRoleList.ContainsSliceElem(
		petition_entity.RoleAuthor,
		petition_entity.RolePerformer,
		petition_entity.RoleOther) {
		return nil
	}

	return &apperrors.PetitionAccessDenied{}
}

func (e *PetitionPlannedActivity) checkAddComment(user *domain.UserIdentity) error {
	// К закрытым заявкам не оставляем
	if e.Petition.IsClosed() {
		return &apperrors.PetitionResolutionClosed{}
	}

	// К заявке с не полученным ответом, комментарий не оставляем
	if e.Petition.StatusID == petition_entity.StatusWaitingFeedback {
		return &apperrors.PetitionAccessDenied{}
	}

	return nil
}

func (e *PetitionPlannedActivity) checkAddWatcher(user *domain.UserIdentity) error {
	// Устанавливаем разрешённые статуса и глобальные роли
	statusFromList := []petition_entity.StatusID{
		petition_entity.StatusProvidedFeedback,
	}
	globalRoleList := []int{
		employee_entity.RoleAdmin,
		employee_entity.RolePlan,
		employee_entity.RoleRg,
		employee_entity.RoleSv,
		employee_entity.RoleOp,
	}

	// Проверяем разрешено ли действие в этом статусе заявки
	if slices.Contains(statusFromList, e.Petition.StatusID) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем разрешено ли действие с системной ролью сотрудника
	if !slices.Contains(globalRoleList, user.RoleID) {
		return &apperrors.PetitionAccessDenied{}
	}

	localRoleList := e.getEmployeeLocalRoleList(user.ID)

	// Проверяем разрешено ли действие с локальной ролью сотрудника в заявке
	if localRoleList.ContainsSliceElem(
		petition_entity.RoleAuthor,
		petition_entity.RolePerformer,
		petition_entity.RoleOther) {
		return nil
	}

	return &apperrors.PetitionAccessDenied{}
}
