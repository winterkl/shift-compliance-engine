package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/pkg/httpresponse"
)

func sendFailureResponse(ctx *gin.Context, status int, response *httpresponse.ErrorResponse) {
	ctx.AbortWithStatusJSON(status, response)
}
func SendBadRequestV2(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusBadRequest,
		httpresponse.NewErrorResponse(err),
	)
}

func SendForbiddenV2(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusForbidden,
		httpresponse.NewErrorResponse(err),
	)
}

func SendUnauthorizedV2(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusUnauthorized,
		httpresponse.NewErrorResponse(err),
	)
}
