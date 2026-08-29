package petition_router

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

func handleError(ctx *gin.Context, err error) {

	if errType, ok := errors.AsType[*apperrors.AccessDenied](err); ok {
		response.SendForbiddenV2(ctx, errType)
		return
	}

	if errType, ok := errors.AsType[*apperrors.ScheduleShiftDayNotExist](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.ScheduleShiftDayNotFound](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionNotFound](err); ok {
		response.SendNotFound(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionCommentNotFound](err); ok {
		response.SendNotFound(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionStatusNotFound](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionIncorrectUpdate](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionAlreadyExist](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.ScheduleShiftDaysNotExist](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}
	if errType, ok := errors.AsType[*apperrors.TransitionStatusIncorrect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.TransitionDataIncorrect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionAccessDenied](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.EmployeeNotFound](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionResolutionClosed](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionCommentEdit](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionOutOfDate](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.TransitionIncorrect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionScheduleIntersect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.DayWorkShiftsIntersect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftMinDuration](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftMaxDuration](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionEditShiftCountDays](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.ProjectPauseRuleNotSet](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.InvalidValue](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftBeginRange](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftEndRange](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftBeginEndDiv](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.WorkShiftBeginMoreEnd](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.IsRequired](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.InvalidValue](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.TimeIsNotMultiple](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*date.PeriodIsEmpty](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}
	if errType, ok := errors.AsType[*apperrors.TransitionTypeIncorrect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.BeyondRange](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.NotDataForExport](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionAlreadyExistDates](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.BeginAfterEnd](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.ScheduleShiftDayIntersect](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionIncorrectType](err); ok {
		response.SendNotFound(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.InvalidValue](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.IsRequiredV2](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.ProjectLinkExchangeIsNotAllowed](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeEmptyShift](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeNotEqualShifts](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeIncorrectData](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeScheduleHasNoShifts](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeScheduleNextDays](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeScheduleMaxDays](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionPlannedActivityEditEmployee](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionPlannedActivityEditPerformer](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionPlannedActivityEditShift](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PetitionExchangeEditShift](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*apperrors.PlannedVacationPetitionCreate](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	response.SendInternalServerError(ctx, err)
}
