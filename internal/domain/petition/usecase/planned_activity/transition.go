package petition_planned_activity_usecase

import (
	"context"
	"log/slog"
	"strings"
	"time"

	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_planned_activity_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_correction_schedule_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	planned_activity_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/event"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) InProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "InProgress"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.InProgress)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - InProgress - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) ReturnInProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "ReturnInProgress"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.ReturnInProgress)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - ReturnInProgress - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Delay(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Delay"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.Delay)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - Delay - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Cancel"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.Cancel)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - Cancel - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Decline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Decline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.Decline)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - Decline - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) WaitFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "WaitFeedback"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.WaitFeedback)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewPlannedWaitFeedbackEvent(plannedActivity, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - WaitFeedback - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) ProvideFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "ProvideFeedback"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.ProvideFeedback)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewPlannedProvideFeedbackEvent(plannedActivity, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - ProvideFeedback - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) WaitBossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "WaitBossApprove"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	approverFioList := make([]string, len(reqData.RecipientIDList))

	for ix := range reqData.RecipientIDList {
		approver, err := uc.employeeRepo.Get(ctx, reqData.RecipientIDList[ix])
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
		}

		plannedActivity.Petition.AddApprover(approver.ID)

		approverFioList[ix] = approver.Fio
	}
	plannedActivity.Petition.AddChange(
		reqData.User.ID,
		petition_entity.PropertyApprovers,
		"",
		strings.Join(approverFioList, ", "),
	)

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.WaitBossApprove)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewPlannedWaitBossApproveEvent(plannedActivity, reqData.User.ID, reqData.RecipientIDList)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - WaitBossApprove - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) BossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "BossApprove"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.BossApprove)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewPlannedBossApproveEvent(plannedActivity, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - BossApprove - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) BossDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "BossDecline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.BossDecline)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewPlannedBossDeclineEvent(plannedActivity, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - BossDecline - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Approve(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Approve"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Проверяем разрешения и вносим изменения в заявку
		if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.Approve)); err != nil {
			return err
		}

		if err = uc.approvePlannedActivity(ctx, plannedActivity); err != nil {
			return err
		}

		return err
	})
	if err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - Approve - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) approvePlannedActivity(ctx context.Context, plannedActivity *petition_planned_activity_entity.PetitionPlannedActivity) error {

	const fnName = "approvePlannedActivity"

	events, eventIDsToDelete, err := uc.preparePlannedActivityEvent(ctx, plannedActivity)
	if err != nil {
		return err
	}

	if err = uc.trm.Do(ctx, func(ctx context.Context) error {

		if len(events) > 0 {
			if err = uc.wsRepo.InsertEvents(ctx, events); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "wsRepo.InsertEvents", err)
			}
		}
		if len(eventIDsToDelete) > 0 {
			if err = uc.wsRepo.DeleteEvents(ctx, eventIDsToDelete); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "wsRepo.DeleteEvents", err)
			}
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

func (uc *UseCase) preparePlannedActivityEvent(ctx context.Context, plannedActivity *petition_planned_activity_entity.PetitionPlannedActivity) ([]schedule_entity.ScheduleShiftDayEvent, []int, error) {

	const fnName = "approvePlannedActivity"

	var events []schedule_entity.ScheduleShiftDayEvent
	var eventIDsToDelete []int

	for ix := range plannedActivity.PlannedActivityEvents {
		var dates = []time.Time{
			plannedActivity.PlannedActivityEvents[ix].End.AddDate(0, 0, -1).Truncate(24 * time.Hour),
			plannedActivity.PlannedActivityEvents[ix].End.Truncate(24 * time.Hour),
		}
		for _, employee := range plannedActivity.PlannedActivityEvents[ix].Employees {

			// Получаем график работы оператора
			operatorRealDays, err := uc.shiftDayRepo.FindByOperatorDates(ctx, employee.ID, schedule_entity.TYPE_REAL, dates)
			if err != nil {
				return events, eventIDsToDelete, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
			}

			data := planned_activity_event.PreparePlannedActivityEventData(
				operatorRealDays,
				plannedActivity.PlannedActivityEvents[ix],
				employee,
				0)
			events = append(events, data.WorkShiftEvents...)
			eventIDsToDelete = append(eventIDsToDelete, data.EventIDToDelete...)
		}
	}

	return events, eventIDsToDelete, nil
}

func (uc *UseCase) SchedulerDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "SchedulerDecline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, plannedActivity, reqData.SetTransitionID(petition_models.SchedulerDecline)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		plannedActivity.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - SchedulerDecline - audit.Create", slog.Any("err", err))
	}

	return nil
}
