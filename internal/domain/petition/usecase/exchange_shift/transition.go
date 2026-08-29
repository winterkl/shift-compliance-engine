package petition_exchange_shift_usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Cancel"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Проверяем разрешения и вносим изменения в заявку
		if err = uc.petitionUC.Transition(ctx, exchangeShift, reqData.SetTransitionID(petition_models.Cancel)); err != nil {
			return err
		}

		// Изменяем статусы откликнувшихся
		exchangeShift.CancelParticipants()

		if err = uc.petitionRepo.UpdateParticipants(ctx, exchangeShift.ExchangeParticipants); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "repo.UpdateParticipants", err)
		}

		return err
	})
	if err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewExchangeCancelEvent(exchangeShift, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		exchangeShift.PetitionID,
		reqData.User.ID,
		petition_exchange_shift_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionExchangeShiftUseCase - Cancel - audit.Create", slog.Any("err", err))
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
	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}

	// Проверяем разрешения и вносим изменения в заявку
	if err = uc.petitionUC.Transition(ctx, exchangeShift, reqData.SetTransitionID(petition_models.Decline)); err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewExchangeDeclineEvent(exchangeShift, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		exchangeShift.PetitionID,
		reqData.User.ID,
		petition_exchange_shift_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionExchangeShiftUseCase - Decline - audit.Create", slog.Any("err", err))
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
	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Проверяем разрешения и вносим изменения в заявку
		if err = uc.petitionUC.Transition(ctx, exchangeShift, reqData.SetTransitionID(petition_models.Approve)); err != nil {
			return err
		}

		if err = uc.approveExchange(ctx, exchangeShift); err != nil {
			return err
		}

		return err
	})
	if err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewExchangeApproveEvent(exchangeShift, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewTransitionAudit(
		exchangeShift.PetitionID,
		reqData.User.ID,
		petition_exchange_shift_models.MpTransitionTo[reqData.TransitionID])
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionExchangeShiftUseCase - Approve - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) approveExchange(ctx context.Context, exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift) error {

	const (
		fnName        = "approveExchange"
		authorIndex   = 0
		operatorIndex = 1
	)

	var shiftDayOperators [2]schedule_entity.ScheduleShiftDay
	var err error

	// Получаем реальную смену автора
	authorShift := exchangeShift.GetAuthorExchangeShift()
	if authorShift == nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "exchangeShift.GetAuthorExchangeShift", &apperrors.PetitionExchangeEmptyShift{})
	}
	shiftDayOperators[authorIndex], err = uc.shiftDayRepo.GetByOperatorDate(
		ctx,
		authorShift.EmployeeID,
		schedule_entity.TYPE_REAL,
		authorShift.Days[0].Day)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.GetByOperatorDate[author]", err)
	}

	// Получаем реальную смену оператора
	operatorShift := exchangeShift.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "exchangeShift.GetExchangeParticipantAcceptedShift", &apperrors.PetitionExchangeEmptyShift{})
	}
	shiftDayOperators[operatorIndex], err = uc.shiftDayRepo.GetByOperatorDate(
		ctx,
		operatorShift.EmployeeID,
		schedule_entity.TYPE_REAL,
		operatorShift.Days[0].Day)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.GetByOperatorDate[operator]", err)
	}

	// Меняем смены операторов
	originalAuthorShiftDay := shiftDayOperators[authorIndex].Clone()

	shiftDayOperators[authorIndex].CopyFrom(&shiftDayOperators[operatorIndex])
	shiftDayOperators[operatorIndex].CopyFrom(originalAuthorShiftDay)

	// Сохраняем новые смены
	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		if err = uc.saveExchangeShift(ctx, shiftDayOperators[authorIndex], shiftDayOperators[operatorIndex].Shift.ProjectID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.splitExchangeShift[author]", err)
		}
		if err = uc.saveExchangeShift(ctx, shiftDayOperators[operatorIndex], shiftDayOperators[authorIndex].Shift.ProjectID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.splitExchangeShift[operator]", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (uc *UseCase) saveExchangeShift(ctx context.Context, newDay schedule_entity.ScheduleShiftDay, projectID int) error {

	const fnName = "saveExchangeShift"

	// Если проекты не отличаются, то не делим график
	if newDay.Shift.ProjectID == projectID {
		if err := uc.shiftDayRepo.Store(ctx, newDay); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.Store", err)
		}

		return nil
	}

	// Получаем оригинальный график
	shift, err := uc.shiftRepo.FindByID(ctx, newDay.ShiftID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.FindByID", err)
	}

	// Интегрируем в него сменный день
	for ix := range shift.Days {
		if shift.Days[ix].Day == newDay.Day {
			shift.Days[ix] = &newDay
		}
	}

	// Разделяем график для смены проекта
	shifts := map[int]schedule_entity.ScheduleShift{
		shift.ID: *shift,
	}

	newShifts := schedule_entity.SplitShifts(shifts, []time.Time{newDay.Day})

	// Сохраняем новые графики
	for ix := range newShifts {
		if newShifts[ix].BeginAt == newDay.Day {
			newShifts[ix].ProjectID = projectID
		}

		if _, err = uc.shiftRepo.Store(ctx, newShifts[ix]); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.Store", err)
		}
	}

	return nil
}
