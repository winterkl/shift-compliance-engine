package petition_usecase

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

const pkgName = "petition_usecase"

type UseCase struct {
	trm          domain.TransactionManager
	petitionRepo iPetitionRepo
	audit        domain.Audit
}

func New(
	trm domain.TransactionManager,
	petitionRepo iPetitionRepo,
	audit domain.Audit,
) *UseCase {
	return &UseCase{
		trm:          trm,
		petitionRepo: petitionRepo,
		audit:        audit,
	}
}

func (uc *UseCase) Transition(ctx context.Context, transitionPetition IPetitionTransition, reqData *petition_dto.TransitionRequest) error {

	const fnName = "Transition"

	// Проверяем можно ли сотруднику изменить состояние
	if err := transitionPetition.CheckTransitionPermission(reqData); err != nil {
		return err
	}

	// Устанавливаем статус и другие параметры в заявке
	transitionPetition.SetTransitionParam(reqData)

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		petition := transitionPetition.TakePetition()

		// Обновляем информацию в заявке
		err := uc.petitionRepo.UpdatePetition(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpdatePetition", err)
		}

		// Добавляем комментарий, если он есть
		if reqData.Comment != "" {
			err = uc.petitionRepo.CreateComment(ctx,
				petition_entity.NewPetitionComment(petition.ID, reqData.User.ID, reqData.Comment))
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
			}
		}

		// Добавляем изменения в заявке
		if len(petition.Changes) > 0 {
			err = uc.petitionRepo.CreateChangeList(ctx, petition.Changes)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "changeRepo.CreateChangeList", err)
			}
		}

		// Добавляем наблюдателей
		if len(petition.Watchers) > 0 {
			err = uc.petitionRepo.UpsertWatchers(ctx, petition)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpsertWatchers", err)
			}
		}

		// Добавляем согласующих
		if len(petition.Approvers) > 0 {
			err = uc.petitionRepo.UpsertApprovers(ctx, petition)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpsertApprovers", err)
			}
		}

		return err
	})

	return err
}

func (uc *UseCase) GetCommentPresets(ctx context.Context, reqData *petition_dto.GetCommentPresetsRequest) ([]string, error) {

	const fnName = "GetCommentPresets"

	if err := reqData.Validate(); err != nil {
		return []string{}, err
	}

	petition, err := uc.petitionRepo.GetPetition(ctx, reqData.PetitionID)
	if err != nil {
		return []string{}, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPetition", err)
	}

	return petition_models.GetCommentPresets(petition.TypeID, reqData.TransitionID), nil
}

func (uc *UseCase) GetPermission(ctx context.Context, reqData *petition_dto.GetPermissionRequest) (*petition_dto.GetPermissionResponse, error) {

	const fnName = "GetPermission"

	respData := petition_dto.NewGetPermissionResponse()

	if err := reqData.Validate(); err != nil {
		return respData, err
	}

	permission, err := uc.petitionRepo.GetPetitionPermission(ctx, reqData.PetitionID)
	if err != nil {
		return respData, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPetitionPermission", err)
	}

	for transitionID := range respData.Transitions {
		if err = permission.ExamTransitionPermission(transitionID, reqData.User); err != nil {
			continue
		}
		respData.SetTransition(transitionID)

	}

	for actionID := range respData.Actions {
		if err = permission.CheckActionPermission(actionID, reqData.User); err != nil {
			continue
		}
		respData.SetAction(actionID)

	}

	return respData, nil
}

func (uc *UseCase) GetAuthorSelectList(ctx context.Context, typeID int) ([]*domain.SelectItemDTO, error) {

	const fnName = "GetAuthorSelectList"

	petitionAuthor, err := uc.petitionRepo.GetAuthorSelectList(ctx, typeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetAuthorSelectList", err)
	}

	return petition_dto.NewAuthorSelectList(petitionAuthor), nil
}

func (uc *UseCase) GetPerformerSelectList(ctx context.Context, typeID int) ([]*domain.SelectItemDTO, error) {

	const fnName = "GetPerformerSelectList"

	petitionPerformer, err := uc.petitionRepo.GetPerformerSelectList(ctx, typeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPerformerSelectList", err)
	}

	return petition_dto.NewPerformerSelectList(petitionPerformer), nil
}

func (uc *UseCase) RemovePetitionScheduleShiftDay(ctx context.Context, reqData *petition_dto.RemovePetitionScheduleShiftDayRequest) error {

	const fnName = "GetPerformerSelectList"

	if err := reqData.Validate(); err != nil {
		return err
	}

	// Ищем заявку
	petition, err := uc.petitionRepo.GetPetition(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPetition", err)
	}
	for _, shift := range petition.ScheduleShifts {
		// Если тип заявки - изменение графика / подработка
		if shift.IsChange() || shift.IsSide() {
			for _, day := range shift.Days {
				// Смотрим есть ли внутри расписания нужный нам день
				if day.ID == reqData.DayID {
					// Удаляем день
					if err = uc.petitionRepo.RemovePetitionScheduleShiftDay(ctx, reqData.DayID); err != nil {
						return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.RemovePetitionScheduleShiftDay", err)
					}

					logEvent := petition_audit.NewPetitionDeleteScheduleAudit(
						day.Day,
						petition.ID,
						reqData.User.ID)
					if err = uc.audit.Create(ctx, logEvent); err != nil {
						_ = error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPetition", err)
					}

					return nil
				}
			}
		}
	}

	// Если день для удаления не найден
	return &apperrors.ScheduleShiftDayNotFound{ID: reqData.DayID}
}
