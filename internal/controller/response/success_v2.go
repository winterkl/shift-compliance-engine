package response

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/pkg/httpresponse"
	paginate_v2 "github.com/winterkl/shift-compliance-engine/pkg/paginate"
)

func sendSuccessResponseV2(ctx *gin.Context, status int, response *httpresponse.SuccessResponse) {
	ctx.JSON(status, response)
}
func SendOkPaginationV2(ctx *gin.Context, data interface{}, paginate *paginate_v2.Pagination) {
	sendSuccessResponseV2(
		ctx,
		http.StatusOK,
		httpresponse.NewSuccessResponse(data, paginate),
	)
}

func SendNoContent(ctx *gin.Context) {
	sendSuccessResponseV2(
		ctx,
		http.StatusNoContent,
		nil,
	)
}

func SetFileStreamHeader(ctx *gin.Context, fileName, contentType string) {
	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	ctx.Header("Content-Type", contentType)
}
