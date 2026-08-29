package petition_exchange_shift_usecase

import (
	"context"
	"fmt"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"log/slog"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) CancelParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error {

	const fnName = "CancelParticipate"

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetExchangeShift", err)
	}

	participate := exchangeShift.GetParticipateByID(reqData.ParticipantID)
	if participate == nil {
		return &apperrors.AccessDenied{}
	}

	err = reqData.VerifyUserAccess(
		participate.ScheduleShift.EmployeeID,
		exchangeShift.Petition.AuthorID,
		petition_exchange_shift_dto.ParticipateActionCancel)
	if err != nil {
		return err
	}

	if participate.StatusID == petition_exchange_shift_entity.WaitExchangeStatus {
		exchangeShift.SetParticipateStatus(
			reqData.ParticipantID,
			petition_exchange_shift_entity.CancelExchangeStatus)

		exchangeShift.Petition.AddChange(
			reqData.User.ID,
			petition_entity.PropertyParticipants,
			"",
			petition_exchange_shift_entity.MpChangeToTitleByParticipateStatus[petition_exchange_shift_entity.CancelExchangeStatus])

		err = uc.updateParticipate(ctx, exchangeShift)
		if err != nil {
			return err
		}
	}

	return nil
}

func (uc *UseCase) RefuseParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error {

	const fnName = "RefuseParticipate"

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetExchangeShift", err)
	}

	participate := exchangeShift.GetParticipateByID(reqData.ParticipantID)
	if participate == nil {
		return &apperrors.AccessDenied{}
	}

	err = reqData.VerifyUserAccess(
		participate.ScheduleShift.EmployeeID,
		exchangeShift.Petition.AuthorID,
		petition_exchange_shift_dto.ParticipateActionRefuse)
	if err != nil {
		return err
	}

	if participate.StatusID == petition_exchange_shift_entity.WaitExchangeStatus {
		exchangeShift.SetParticipateStatus(
			reqData.ParticipantID,
			petition_exchange_shift_entity.RefusedExchangeStatus)

		exchangeShift.Petition.AddChange(
			reqData.User.ID,
			petition_entity.PropertyParticipants,
			"",
			fmt.Sprintf(
				petition_exchange_shift_entity.MpChangeToTitleByParticipateStatus[petition_exchange_shift_entity.RefusedExchangeStatus],
				participate.ScheduleShift.Employee.Fio))

		err = uc.updateParticipate(ctx, exchangeShift)
		if err != nil {
			return err
		}

		// Выполняем ивент для перехода
		event := petition_event.NewExchangeParticipateRefuseEvent(exchangeShift, participate.ScheduleShift.EmployeeID)
		_ = uc.dispatcher.Ring(event.Name, event)
	}

	return nil
}

func (uc *UseCase) AcceptParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error {

	const fnName = "AcceptParticipate"

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetExchangeShift", err)
	}

	participant := exchangeShift.GetParticipateByID(reqData.ParticipantID)
	if participant == nil {
		return &apperrors.AccessDenied{}
	}

	err = reqData.VerifyUserAccess(
		participant.ScheduleShift.EmployeeID,
		exchangeShift.Petition.AuthorID,
		petition_exchange_shift_dto.ParticipateActionAccept)
	if err != nil {
		return err
	}

	if participant.StatusID == petition_exchange_shift_entity.WaitExchangeStatus {

		systemEmployee, err := uc.employeeRepo.GetByLogin(ctx, employee_entity.SystemEmployeeLogin)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.GetByLogin", err)
		}

		petitionStatus := exchangeShift.GetAcceptParticipatePetitionStatus()
		petition_exchange_shift_entity.MpParamParticipateApproveSetter[petitionStatus](
			exchangeShift,
			participant,
			&systemEmployee,
			reqData.User)

		var refuseOperatorIDs []int
		for _, part := range exchangeShift.ExchangeParticipants {
			if part.ID != reqData.ParticipantID && part.StatusID == petition_exchange_shift_entity.WaitExchangeStatus {
				part.StatusID = petition_exchange_shift_entity.RefusedExchangeStatus
				refuseOperatorIDs = append(refuseOperatorIDs, part.ScheduleShift.EmployeeID)
			}
		}

		err = uc.updateParticipate(ctx, exchangeShift)
		if err != nil {
			return err
		}

		err = uc.auditAcceptParticipate(ctx, exchangeShift, reqData.User, systemEmployee.ID, petitionStatus, refuseOperatorIDs)
		if err != nil {
			return err
		}
	}

	return err
}

func (uc *UseCase) auditAcceptParticipate(ctx context.Context,
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift,
	user *domain.UserIdentity,
	systemEmployeeID int,
	statusID petition_entity.StatusID,
	recipientIDs []int) error {

	switch statusID {
	case petition_entity.StatusApproved:
		event := petition_event.NewExchangeParticipateApproveEvent(exchangeShift, recipientIDs)
		_ = uc.dispatcher.Ring(event.Name, event)

		event = petition_event.NewExchangeApproveEvent(exchangeShift, systemEmployeeID)
		_ = uc.dispatcher.Ring(event.Name, event)
	case petition_entity.StatusWaitingBossApprove:
		event := petition_event.NewExchangeParticipateWaitBossApproveEvent(exchangeShift, recipientIDs)
		_ = uc.dispatcher.Ring(event.Name, event)
	}

	logEvent := petition_audit.NewTransitionAudit(exchangeShift.PetitionID, user.ID, statusID)
	if err := uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("ExchangeShiftUseCase - auditAcceptParticipate - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) updateParticipate(
	ctx context.Context,
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift) error {
	const fnName = "updateAcceptParticipate"

	if err := uc.trm.Do(ctx, func(ctx context.Context) error {

		petition := exchangeShift.TakePetition()

		// Обновляем информацию в заявке, если есть
		if err := uc.petitionRepo.UpdatePetition(ctx, petition); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpdatePetition", err)
		}

		// Обновляем список откликнувшихся
		if err := uc.petitionRepo.UpdateParticipants(ctx, exchangeShift.ExchangeParticipants); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpdateParticipants", err)
		}

		// Добавляем изменения в заявке
		if len(petition.Changes) > 0 {
			err := uc.petitionRepo.CreateChangeList(ctx, petition.Changes)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateChangeList", err)
			}
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}
