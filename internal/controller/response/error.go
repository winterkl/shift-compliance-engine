package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/pkg/httpresponse"
)

func failureResponseV2(ctx *gin.Context, status int, response *httpresponse.ErrorResponseV2) {
	ctx.AbortWithStatusJSON(status, response)
}

func failureResponse(ctx *gin.Context, status int, response httpresponse.Response) {
	ctx.AbortWithStatusJSON(status, response)
}

func SendInternalServerError(ctx *gin.Context, err error) {
	_ = ctx.Error(err)
	failureResponse(ctx, http.StatusInternalServerError, httpresponse.Response{
		Message: "Internal Server Error",
		Data:    nil,
	})
}

func SendEntityTooLarge(ctx *gin.Context, limit int64) {
	failureResponseV2(ctx, http.StatusRequestEntityTooLarge, httpresponse.NewErrorResponseV2(
		&apperrors.ReqDataIsTooLarge{
			Limit: limit,
		},
	))
}

func SendBadRequest(ctx *gin.Context, message string) {
	failureResponse(ctx, http.StatusBadRequest, httpresponse.Response{
		Message: message,
		Data:    nil,
	})
}

func SendBadRequestWithData(ctx *gin.Context, message string, data interface{}) {
	failureResponse(ctx, http.StatusBadRequest, httpresponse.Response{
		Message: message,
		Data:    &data,
	})
}

func SendNotFound(ctx *gin.Context, message string) {
	failureResponse(ctx, http.StatusNotFound, httpresponse.Response{
		Message: message,
		Data:    nil,
	})
}

func SendValidError(ctx *gin.Context, data interface{}) {
	failureResponse(ctx, http.StatusBadRequest, httpresponse.Response{
		Message: "validation error",
		Data:    data,
	})
}
