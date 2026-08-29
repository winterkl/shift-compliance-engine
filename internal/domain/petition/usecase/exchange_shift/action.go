package petition_exchange_shift_usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) AddComment(ctx context.Context, reqData *petition_dto.AddCommentRequest) error {

	const fnName = "AddComment"

	// Валидируем входные параметры
	if err := reqData.Validate(); err != nil {
		return err
	}

	// Получаем заявку на обмен сменами
	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.PetitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}

	// Проверяем разрешения
	if err = exchangeShift.CheckActionPermission(petition_models.AddComment, reqData.User); err != nil {
		return err
	}

	// Добавляем комментарий
	err = uc.petitionRepo.CreateComment(ctx,
		petition_entity.NewPetitionComment(exchangeShift.PetitionID, reqData.User.ID, reqData.Comment))
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
	}

	// Выполняем ивент для перехода
	event := petition_event.NewExchangeAddCommentEvent(exchangeShift, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	// Создаём аудит изменений
	logEvent := petition_audit.NewCommentAddAudit(exchangeShift.PetitionID, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionExchangeShiftUseCase - AddComment - audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *UseCase) Participate(ctx context.Context, reqData *petition_exchange_shift_dto.ParticipateRequest) error {
	const fnName = "Participate"

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.ID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}

	// Проверяем разрешения
	if err = exchangeShift.CheckActionPermission(petition_models.Participate, reqData.User); err != nil {
		return err
	}

	// День со сменой
	day, err := uc.shiftDayRepo.Get(ctx, reqData.ExchangeDay.ID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.shiftDayRepo.Get", err)
	}

	authorShift := exchangeShift.GetAuthorExchangeShift()
	if authorShift.ProjectID != day.Shift.ProjectID {
		if err = uc.checkProjectLinkExist(ctx, authorShift.ProjectID, day.Shift.ProjectID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.checkProjectLinkExist", err)
		}
	}

	ssDay := reqData.ExchangeDay.MapDay()
	exchangeScheduleShift := schedule_entity.NewScheduleShiftExchange(
		time.Time(reqData.ExchangeDay.Date),
		[]*schedule_entity.ScheduleShiftDay{ssDay},
		day.Shift.ProjectSchemeID,
		day.Shift.ProjectID,
		reqData.User.ID,
	)

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		exchangeScheduleShift, err = uc.shiftRepo.StorePetitionV2(ctx, exchangeScheduleShift)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.StorePetitionV2", err)
		}

		participant := exchangeShift.AddParticipant(exchangeScheduleShift.ID)

		err = uc.petitionRepo.CreateParticipant(ctx, participant)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateParticipants", err)
		}

		petition := exchangeShift.TakePetition()
		petition.AddChange(
			reqData.User.ID,
			petition_entity.PropertyParticipants,
			"",
			fmt.Sprintf("Оставил отклик на %s", time.Time(reqData.ExchangeDay.Date).Format("02.01.06")))

		if len(exchangeShift.Petition.Changes) > 0 {
			err = uc.petitionRepo.CreateChangeList(ctx, exchangeShift.Petition.Changes)
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "changeRepo.CreateChangeList", err)
			}
		}

		return nil
	})

	// Выполняем ивент для перехода
	event := petition_event.NewExchangeParticipateEvent(exchangeShift, reqData.User.ID)
	_ = uc.dispatcher.Ring(event.Name, event)

	return err
}

func (uc *UseCase) checkProjectLinkExist(ctx context.Context, authorProjectID, operatorProjectID int) error {

	const fnName = "checkProjectLinkExist"

	authorProjectLinks, err := uc.projectLinkRepo.GetLinks(ctx, authorProjectID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "projectLinkRepo.GetLinks", err)
	}

	for ix := range authorProjectLinks {
		if authorProjectLinks[ix].RelatedProjectID == operatorProjectID {
			return nil
		}
	}

	return &apperrors.ProjectLinkExchangeIsNotAllowed{}
}
