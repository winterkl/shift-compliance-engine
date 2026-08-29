package petition_correction_schedule_usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
)

func (uc *UseCase) AddWatchers(ctx context.Context, reqData *petition_dto.AddWatchersRequest) error {

	const fnName = "AddWatchers"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения
	if err = correctionSchedule.CheckActionPermission(petition_models.AddWatcher, reqData.User); err != nil {
		return err
	}

	petition := correctionSchedule.TakePetition()

	watcherFioList := make([]string, len(reqData.WatcherIDList))

	for ix := range reqData.WatcherIDList {
		watcher, err := uc.employeeRepo.Get(ctx, reqData.WatcherIDList[ix])
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
		}

		petition.AddWatcher(watcher.ID)

		watcherFioList[ix] = watcher.Fio
	}
	petition.AddChange(reqData.User.ID, petition_entity.PropertyWatchers, "", strings.Join(watcherFioList, ", "))

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Добавляем изменения в заявке
		if len(petition.Changes) > 0 {
			err = uc.petitionRepo.CreateChangeList(ctx, petition.Changes)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateChangeList", err)
			}
		}
		// Добавляем наблюдателей
		if len(petition.Watchers) > 0 {
			err = uc.petitionRepo.UpsertWatchers(ctx, petition)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpsertWatchers", err)
			}
		}

		return err
	})
	if err != nil {
		return err
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionAddWatchersEvent(correctionSchedule, reqData.User.ID, reqData.WatcherIDList)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewAddWatcherAudit(correctionSchedule.PetitionID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - AddWatchers - audit.Create", slog.Any("err", err))
		_ = error_utils.NewWrapLogError(pkgName, fnName, "audit.Create", err)
	}

	return nil
}

func (uc *UseCase) AddComment(ctx context.Context, reqData *petition_dto.AddCommentRequest) error {

	const fnName = "AddComment"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения
	if err = correctionSchedule.CheckActionPermission(petition_models.AddComment, reqData.User); err != nil {
		return err
	}

	// Добавляем комментарий
	err = uc.petitionRepo.CreateComment(ctx,
		petition_entity.NewPetitionComment(correctionSchedule.PetitionID, reqData.User.ID, reqData.Comment))
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
	}

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionAddCommentEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewCommentAddAudit(correctionSchedule.PetitionID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - AddComment - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) EditPerformer(ctx context.Context, reqData *petition_dto.EditPerformerRequest) error {

	const fnName = "EditPerformer"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения
	if err = correctionSchedule.CheckActionPermission(petition_models.EditPerformer, reqData.User); err != nil {
		return err
	}

	// Берём заявку для удобства
	petition := correctionSchedule.TakePetition()

	// Устанавливаем новое значение
	petition.PerformerID = reqData.PerformerID

	// Получаем нового планировщика, чтобы использовать его для изменений
	performer, err := uc.employeeRepo.Get(ctx, reqData.PerformerID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	var performerFrom string
	if petition.Performer != nil {
		performerFrom = petition.Performer.Fio
	}
	petition.AddChange(
		reqData.User.ID,
		petition_entity.PropertyPerformer,
		performerFrom,
		performer.Fio)

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		// Обновляем информацию в заявке
		err = uc.petitionRepo.UpdatePetition(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpdatePetition", err)
		}

		petition.Performer = &performer

		// Добавляем комментарий, если есть
		if reqData.Comment != "" {
			err = uc.petitionRepo.CreateComment(ctx,
				petition_entity.NewPetitionComment(correctionSchedule.PetitionID, reqData.User.ID, reqData.Comment))
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
			}
		}

		// Добавляем изменения в заявке
		if len(petition.Changes) > 0 {
			err = uc.petitionRepo.CreateChangeList(ctx, petition.Changes)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateChangeList", err)
			}
		}

		return err
	})

	// Выполняем ивент для перехода
	event := petition_event.NewCorrectionEditPerformerEvent(correctionSchedule, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewEditPerformerAudit(correctionSchedule.Petition, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - EditPerformer - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) EditShift(ctx context.Context, reqData *petition_dto.EditShiftRequest) error {
	const fnName = "EditShift"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на изменение смены
	correctionSchedule, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Проверяем разрешения
	if err = correctionSchedule.CheckActionPermission(petition_models.EditShift, reqData.User); err != nil {
		return err
	}

	petition := correctionSchedule.TakePetition()

	var editableShift, newShift *schedule_entity.ScheduleShift
	// Текущая смена по заявке
	editableShift = petition.GetEditableShift()
	if editableShift.ID == 0 {
		return &apperrors.PetitionIncorrectUpdate{}
	}

	// Проверка, что кол-во редактируемых дней в заявке совпадает
	ssDays := petition_models.MapDays(reqData.Days)
	if len(editableShift.Days) != len(ssDays) {
		return &apperrors.PetitionEditShiftCountDays{
			OriginalCount: len(editableShift.Days),
			NewCount:      len(ssDays),
		}
	}
	// Проверка, что смены в одном дне не пересекаются
	for _, ssDay := range ssDays {
		if err = ssDay.Valid(); err != nil {
			return err
		}
	}

	dates := petition_models.GetDates(reqData.Days)
	beginAt, endAt := period.GetMinMaxDate(dates)

	// Создание новой смены
	switch {
	case petition.TypeID == petition_entity.TypeChangeSchedule:
		newShift = schedule_entity.NewScheduleShiftChanged(beginAt, endAt, editableShift.Employee, editableShift.Project, ssDays)
	case petition.TypeID == petition_entity.TypeSideSchedule:
		newShift = schedule_entity.NewScheduleShiftSide(beginAt, endAt, editableShift.Employee, editableShift.Project, ssDays)
	default:
		return &apperrors.PetitionIncorrectUpdate{}
	}

	if !schedule_entity.CompareDays(editableShift.Days, newShift.Days) {

		err = uc.changeDays(ctx, editableShift.Days, newShift.Days)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "changeDays", err)
		}
	}

	logEvent := petition_audit.NewEditScheduleAudit(petition.ID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - EditShift - audit.Create", slog.Any("err", err))
	}

	return err
}
