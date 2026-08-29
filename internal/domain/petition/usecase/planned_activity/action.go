package petition_planned_activity_usecase

import (
	"context"
	"log/slog"
	"strings"

	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) AddWatchers(ctx context.Context, reqData *petition_dto.AddWatchersRequest) error {

	const fnName = "AddWatchers"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения
	if err = plannedActivity.CheckActionPermission(petition_models.AddWatcher, reqData.User); err != nil {
		return err
	}

	petition := plannedActivity.TakePetition()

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
	event := petition_event.NewPlannedAddWatchersEvent(plannedActivity, reqData.User.ID, reqData.WatcherIDList)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewAddWatcherAudit(plannedActivity.PetitionID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - AddWatchers - audit.Create", slog.Any("err", err))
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

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения
	if err = plannedActivity.CheckActionPermission(petition_models.AddComment, reqData.User); err != nil {
		return err
	}

	// Добавляем комментарий
	err = uc.petitionRepo.CreateComment(ctx,
		petition_entity.NewPetitionComment(plannedActivity.PetitionID, reqData.User.ID, reqData.Comment))
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
	}

	// Создаём аудит изменений
	logEvent := petition_audit.NewCommentAddAudit(plannedActivity.PetitionID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - AddComment - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) EditPerformer(ctx context.Context, reqData *petition_dto.EditPerformerRequest) error {

	const fnName = "EditPerformer"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку по планируемой деятельности
	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Проверяем разрешения
	if err = plannedActivity.CheckActionPermission(petition_models.EditPerformer, reqData.User); err != nil {
		return err
	}

	// Берём заявку для удобства
	petition := plannedActivity.TakePetition()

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
				petition_entity.NewPetitionComment(plannedActivity.PetitionID, reqData.User.ID, reqData.Comment))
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
	event := petition_event.NewPlannedEditPerformerEvent(plannedActivity, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewEditPerformerAudit(plannedActivity.Petition, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionPlannedActivityUseCase - EditPerformer - audit.Create", slog.Any("err", err))
	}

	return nil
}
