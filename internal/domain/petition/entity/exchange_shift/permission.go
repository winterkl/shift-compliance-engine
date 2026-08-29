package petition_exchange_shift_entity

import (
	"fmt"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"slices"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift"
	slice_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/slice"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

// Методы перехода (Transition)

// CheckTransitionPermission :: Проверка разрешений для перехода
func (e *PetitionExchangeShift) CheckTransitionPermission(reqData *petition_dto.TransitionRequest) error {

	// Проверяем обязательные правила
	if err := e.ExamTransitionPermission(reqData.TransitionID, reqData.User); err != nil {
		return err
	}

	// Проверяем обязательный ли комментарий для перехода
	if petition_exchange_shift_models.MpTransitionCommentRequired[reqData.TransitionID] && reqData.Comment == "" {
		return &apperrors.TransitionDataIncorrect{Name: "комментарий"}
	}

	return nil
}

func (e *PetitionExchangeShift) ExamTransitionPermission(transition petition_models.TransitionID, user *domain.UserIdentity) error {

	// Проверяем можно ли переходить в этот статус
	_, ok := petition_exchange_shift_models.MpTransitionTo[transition]
	if !ok {
		return &apperrors.TransitionTypeIncorrect{Status: petition_models.MpTransitionTitle[transition], Type: e.Petition.Type.Title}
	}

	// Проверяем можно ли переходить из текущего статуса в новый
	if !slices.Contains(petition_exchange_shift_models.MpTransitionFrom[transition], e.Petition.StatusID) {
		return &apperrors.TransitionStatusIncorrect{Status: e.Petition.Status.Title}
	}

	// Проверяем можно ли сотруднику совершить действие с его текущей системной ролью
	if !slices.Contains(petition_exchange_shift_models.MpTransitionGlobalRoles[transition], user.RoleID) {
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
		petition_exchange_shift_models.MpTransitionLocalRoles[transition]) {
		return &apperrors.PetitionAccessDenied{}
	}

	return nil
}

// SetTransitionParam :: Установка параметров после перехода
func (e *PetitionExchangeShift) SetTransitionParam(reqData *petition_dto.TransitionRequest) {
	// Меняем статус заявки
	statusID := petition_exchange_shift_models.MpTransitionTo[reqData.TransitionID]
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

type paramSetter func(e *PetitionExchangeShift, user *domain.UserIdentity)

var mpParamSetter = map[petition_models.TransitionID]paramSetter{
	petition_models.Cancel:  (*PetitionExchangeShift).setCancelParam,
	petition_models.Decline: (*PetitionExchangeShift).setDeclineParam,
	petition_models.Approve: (*PetitionExchangeShift).setApproveParam,
}

func (e *PetitionExchangeShift) setCancelParam(user *domain.UserIdentity) {
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

func (e *PetitionExchangeShift) setDeclineParam(user *domain.UserIdentity) {
	var performer string
	if e.Petition.Performer != nil {
		performer = e.Petition.Performer.Fio
	}
	// Добавляем изменения в заявку
	e.Petition.AddChange(
		user.ID,
		petition_entity.PropertyPerformer,
		performer,
		user.FIO)

	e.Petition.PerformerID = user.ID
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

func (e *PetitionExchangeShift) setApproveParam(user *domain.UserIdentity) {
	var performer string
	if e.Petition.Performer != nil {
		performer = e.Petition.Performer.Fio
	}
	// Добавляем изменения в заявку
	e.Petition.AddChange(
		user.ID,
		petition_entity.PropertyPerformer,
		performer,
		user.FIO)

	e.Petition.PerformerID = user.ID
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
}

// CheckActionPermission :: Проверка разрешений для действия
func (e *PetitionExchangeShift) CheckActionPermission(action petition_models.ActionID, user *domain.UserIdentity) error {

	// Проверяем разрешено ли действие с этой заявкой
	_, ok := petition_exchange_shift_models.MpAction[action]
	if !ok {
		return &apperrors.PetitionAccessDenied{}
	}

	// Вызываем проверку
	if err := e.checkAction(action, user); err != nil {
		return err
	}

	return nil
}

type permissionChecker func(e *PetitionExchangeShift, user *domain.UserIdentity) error

var mpPermissionChecker = map[petition_models.ActionID]permissionChecker{
	petition_models.AddComment:   (*PetitionExchangeShift).checkAddComment,
	petition_models.Participate:  (*PetitionExchangeShift).checkParticipate,
	petition_models.ScheduleWork: (*PetitionExchangeShift).checkScheduleWork,
}

func (e *PetitionExchangeShift) checkAction(action petition_models.ActionID, user *domain.UserIdentity) error {
	checker, ok := mpPermissionChecker[action]
	if !ok {
		return &apperrors.PetitionAccessDenied{}
	}

	return checker(e, user)
}

func (e *PetitionExchangeShift) checkAddComment(user *domain.UserIdentity) error {
	// Устанавливаем разрешённые статуса и глобальные роли
	statusFromList := []petition_entity.StatusID{
		petition_entity.StatusWaitingBossApprove,
		petition_entity.StatusWaitingExchange,
	}
	globalRoleList := []int{
		employee_entity.RoleOp,
		employee_entity.RoleAdmin,
		employee_entity.RoleSv,
		employee_entity.RoleRg,
	}

	// К закрытым заявкам не оставляем
	if e.Petition.IsClosed() {
		return &apperrors.PetitionResolutionClosed{}
	}

	// Проверяем разрешено ли действие в этом статусе заявки
	if !slices.Contains(statusFromList, e.Petition.StatusID) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем разрешено ли действие с системной ролью сотрудника
	if !user.HasRole(globalRoleList) {
		return &apperrors.PetitionAccessDenied{}
	}

	localRoleList := e.getEmployeeLocalRoleList(user.ID)

	// Проверяем разрешено ли действие с локальной ролью сотрудника в заявке
	if user.IsOperator() {
		if localRoleList.ContainsSliceElem(petition_entity.RoleAuthor, petition_entity.RoleParticipant) {
			return nil
		}
		return &apperrors.PetitionAccessDenied{}
	}

	if localRoleList.ContainsSliceElem(petition_entity.RoleAuthor, petition_entity.RoleOther) {
		return nil
	}

	return &apperrors.PetitionAccessDenied{}
}

func (e *PetitionExchangeShift) checkParticipate(user *domain.UserIdentity) error {

	localRoleList := e.getEmployeeLocalRoleList(user.ID)

	// Проверяем разрешено ли действие с локальной ролью сотрудника в заявке
	if localRoleList.ContainsSliceElem(petition_entity.RoleAuthor, petition_entity.RoleParticipant) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем разрешено ли действие в этом статусе заявки
	if !slices.Contains([]int{petition_entity.StatusWaitingExchange}, e.Petition.StatusID) {
		return &apperrors.PetitionAccessDenied{}
	}

	// Проверяем разрешено ли действие с системной ролью сотрудника
	if !user.HasRole([]int{employee_entity.RoleOp}) {
		return &apperrors.PetitionAccessDenied{}
	}

	return nil
}

func (e *PetitionExchangeShift) checkScheduleWork(user *domain.UserIdentity) error {
	// Устанавливаем разрешённые статуса и глобальные роли
	statusFromList := []petition_entity.StatusID{
		petition_entity.StatusWaitingBossApprove,
		petition_entity.StatusWaitingExchange,
	}
	globalRoleList := []int{
		employee_entity.RoleAdmin,
		employee_entity.RoleSv,
		employee_entity.RoleRg,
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

type paramParticipateApproveSetter func(
	e *PetitionExchangeShift,
	participant *PetitionExchangeParticipants,
	systemEmployee *employee_entity.Employee,
	user *domain.UserIdentity)

var MpParamParticipateApproveSetter = map[petition_entity.StatusID]paramParticipateApproveSetter{
	petition_entity.StatusApproved:           (*PetitionExchangeShift).setParticipateApprove,
	petition_entity.StatusWaitingBossApprove: (*PetitionExchangeShift).setParticipateWaitingBossApprove,
}

func (e *PetitionExchangeShift) setParticipateApprove(
	participant *PetitionExchangeParticipants,
	systemEmployee *employee_entity.Employee,
	user *domain.UserIdentity) {
	var performer string
	if e.Petition.Performer != nil {
		performer = e.Petition.Performer.Fio
	}
	// Добавляем изменения в заявку
	e.Petition.AddChange(
		systemEmployee.ID,
		petition_entity.PropertyPerformer,
		performer,
		systemEmployee.Fio)

	e.Petition.AddChange(
		systemEmployee.ID,
		petition_entity.PropertyStatus,
		e.Petition.Status.Title,
		petition_entity.MpStatusTitle[petition_entity.StatusApproved])

	acceptedShift := e.GetExchangeParticipantAcceptedShift()
	if acceptedShift != nil {
		e.Petition.AddChange(
			user.ID,
			petition_entity.PropertyParticipants,
			"",
			fmt.Sprintf(
				MpChangeToTitleByParticipateStatus[AcceptedExchangeStatus],
				acceptedShift.Employee.Fio))
	}

	e.SetParticipateStatus(
		participant.ID,
		AcceptedExchangeStatus)
	e.Petition.StatusID = petition_entity.StatusApproved
	e.Petition.UpdatedAt = time_utils.NowTimeUTC()
	e.Petition.ClosedAt = time_utils.NowTimeUTC()
	e.Petition.PerformerID = systemEmployee.ID
}

func (e *PetitionExchangeShift) setParticipateWaitingBossApprove(
	participant *PetitionExchangeParticipants,
	systemEmployee *employee_entity.Employee,
	user *domain.UserIdentity) {

	e.Petition.AddChange(
		systemEmployee.ID,
		petition_entity.PropertyStatus,
		e.Petition.Status.Title,
		petition_entity.MpStatusTitle[petition_entity.StatusWaitingBossApprove])

	acceptedShift := e.GetExchangeParticipantAcceptedShift()
	if acceptedShift != nil {
		e.Petition.AddChange(
			user.ID,
			petition_entity.PropertyParticipants,
			"",
			fmt.Sprintf(
				MpChangeToTitleByParticipateStatus[AcceptedExchangeStatus],
				acceptedShift.Employee.Fio))
	}

	e.SetParticipateStatus(
		participant.ID,
		AcceptedExchangeStatus)
	e.Petition.StatusID = petition_entity.StatusWaitingBossApprove
	e.Petition.UpdatedAt = time_utils.NowTimeUTC()
}
