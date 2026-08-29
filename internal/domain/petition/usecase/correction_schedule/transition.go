package petition_correction_schedule_usecase

import (
	"context"
	"log/slog"
	"strings"

	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_correction_schedule_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) InProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "InProgress"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.InProgress)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - InProgress - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) ReturnInProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "ReturnInProgress"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.ReturnInProgress)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - ReturnInProgress - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Delay(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Delay"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.Delay)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - Delay - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Cancel"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.Cancel)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - Cancel - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Decline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Decline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.Decline)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionDeclineEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - Decline - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) WaitFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "WaitFeedback"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.WaitFeedback)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionWaitFeedbackEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - WaitFeedback - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) ProvideFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "ProvideFeedback"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.ProvideFeedback)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionProvideFeedbackEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - ProvideFeedback - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) WaitBossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "WaitBossApprove"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	rgIDList := correctionSchedule.Petition.GetRgIDList()
	if len(rgIDList) == 0 {
		return nil
	}

	approverFioList := make([]string, len(rgIDList))

	for ix := range rgIDList {
		approver, err := uc.employeeRepo.Get(ctx, rgIDList[ix])
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
		}

		correctionSchedule.Petition.AddApprover(approver.ID)

		approverFioList[ix] = approver.Fio
	}
	correctionSchedule.Petition.AddChange(
		reqData.User.ID,
		petition_entity.PropertyApprovers,
		"",
		strings.Join(approverFioList, ", "),
	)

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.WaitBossApprove)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionWaitBossApproveEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - WaitBossApprove - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) BossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "BossApprove"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.BossApprove)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionBossApproveEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - BossApprove - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) BossDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "BossDecline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.BossDecline)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionBossDeclineEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - BossDecline - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Approve(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Approve"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Проверяем разрешения и вносим изменения в заявку
		if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.Approve)); err != nil {
			return err
		}

		switch correctionSchedule.Petition.TypeID {
		case petition_entity.TypeChangeSchedule:
			if err = uc.approveChangeSchedule(ctx, correctionSchedule); err != nil {
				return err
			}
		case petition_entity.TypeSideSchedule:
			if err = uc.approveSideSchedule(ctx, correctionSchedule); err != nil {
				return err
			}
		}

		return err
	})
	if err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionApproveEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - Approve - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) SchedulerDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "SchedulerDecline"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, correctionSchedule, reqData.SetTransitionID(petition_models.SchedulerDecline)); err != nil {
		return err
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		correctionSchedule.PetitionID,
		reqData.User.ID,
		petition_correction_schedule_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - SchedulerDecline - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) approveChangeSchedule(ctx context.Context, correctionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule) error {

	const fnName = "approveChangeSchedule"

	scheduleShift := &schedule_entity.ScheduleShift{}

	for ix := range correctionSchedule.Petition.ScheduleShifts {
		if !correctionSchedule.Petition.ScheduleShifts[ix].IsChange() {
			continue
		}
		scheduleShift = correctionSchedule.Petition.ScheduleShifts[ix]
	}

	// Дни смены на изменение
	changeDays := scheduleShift.Days
	dates := scheduleShift.GetDates()

	// Дни текущего графика работы
	days, err := uc.shiftDayRepo.FindByOperatorDates(ctx, correctionSchedule.OperatorID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}

	if len(days) > 0 {
		err = uc.changeDays(ctx, days, changeDays)
		if err != nil {
			return err
		}
	}

	return nil
}

func (uc *UseCase) approveSideSchedule(ctx context.Context, correctionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule) error {

	const fnName = "approveSideSchedule"

	scheduleShift := &schedule_entity.ScheduleShift{}

	for ix := range correctionSchedule.Petition.ScheduleShifts {
		if !correctionSchedule.Petition.ScheduleShifts[ix].IsSide() {
			continue
		}
		scheduleShift = correctionSchedule.Petition.ScheduleShifts[ix]
	}

	// Дни смены на продление
	sideDays := scheduleShift.Days
	dates := scheduleShift.GetDates()

	// Дни текущего графика работы
	days, err := uc.shiftDayRepo.FindByOperatorDates(ctx, correctionSchedule.OperatorID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}

	if len(days) > 0 {
		// Проход по всем дням в текущем графике работы
		for _, day := range days {
			// Проход по всем дням в смене на продление
			for _, sideDay := range sideDays {
				// Нам нужно перенести данные из дня в смене на продление в день текущем графике работы
				if sideDay.Day.Equal(day.Day) {
					if len(sideDay.WorkShifts) == 0 {
						continue
					}
					day.DayTypeID = schedule_entity.DayTypeWorkID

					for _, ws := range sideDay.WorkShifts {
						day.AddWorkShift(ws.Begin, ws.End)
					}

					if err = day.Valid(); err != nil {
						return error_utils.NewWrapLogError(pkgName, fnName, "day.Valid", err)
					}

					if err = uc.shiftDayRepo.Store(ctx, *day); err != nil {
						return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.Store", err)
					}
				}
			}
		}
	}

	return nil
}

func (uc *UseCase) changeDays(ctx context.Context, realDays, changeDays []*schedule_entity.ScheduleShiftDay) error {

	const fnName = "changeDays"

	for _, realDay := range realDays {
		for _, changeDay := range changeDays {
			if changeDay.Day.Equal(realDay.Day) {
				realDay.CopyFrom(changeDay)
				for ix := range realDay.WorkShifts {
					realDay.WorkShifts[ix].Events = nil
				}
				err := uc.shiftDayRepo.Store(ctx, *realDay)
				if err != nil {
					return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.Store", err)
				}
			}
		}
	}

	return nil
}
