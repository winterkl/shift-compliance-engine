package tk_template_router

import (
	"errors"

	"github.com/gin-gonic/gin"
	app_errors "github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

func handleError(ctx *gin.Context, err error) {

	if errType, ok := errors.AsType[*paginate.InvalidPage](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}
	if errType, ok := errors.AsType[*app_errors.ObjectAlreadyInUse](err); ok {
		response.SendBadRequestV2(ctx, errType)
		return
	}

	if errType, ok := errors.AsType[*app_errors.TKTemplateTypeNotFound](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.TKTemplateTypeAlreadyExists](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.UnknownParamValue](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.IsRequired](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.InvalidValue](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.TKTemplateTypeNotFound](err); ok {
		response.SendBadRequest(ctx, errType.Error())
		return
	}

	if errType, ok := errors.AsType[*app_errors.EmployeeNotFound](err); ok {
		response.SendNotFound(ctx, errType.Error())
		return
	}

	response.SendInternalServerError(ctx, err)
}
