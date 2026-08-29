package response

import (
	"bytes"
	"net/http"
	"net/url"
	"path"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/pkg/httpresponse"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

type mimeType = string

const (
	MimeCsv    mimeType = "text/csv"
	MimeXlsx   mimeType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	MimeBinary mimeType = "application/octet-stream"
)

type extType = string

const (
	extCsv  extType = ".csv"
	extXlsx extType = ".xlsx"
)

func successResponse(ctx *gin.Context, status int, response *httpresponse.Response) {
	ctx.JSON(status, response)
}

func NoContent(ctx *gin.Context) {
	successResponse(
		ctx,
		http.StatusNoContent,
		nil,
	)
}

func SendOk(ctx *gin.Context) {
	successResponse(ctx, http.StatusOK, &httpresponse.Response{
		Message: "ok",
		Data:    nil,
	})
}

func SendOkData(ctx *gin.Context, data interface{}) {
	successResponse(ctx, http.StatusOK, &httpresponse.Response{
		Message: "ok",
		Data:    &data,
	})
}

func SendOkDataPagination(ctx *gin.Context, data interface{}, pagination *paginate.Pagination) {
	successResponse(ctx, http.StatusOK, &httpresponse.Response{
		Message:    "ok",
		Pagination: pagination,
		Data:       data,
	})
}

func SendOkFile(ctx *gin.Context, buffer *bytes.Buffer, fileName, contentType string) {
	// Устанавливаем заголовки для скачивания файла
	ctx.Header("Content-Disposition", "attachment; filename="+fileName)
	// Отправляем файл
	ctx.Data(http.StatusOK, contentType, buffer.Bytes())
}

func SendOkFileV2(ctx *gin.Context, buffer *bytes.Buffer, fileName string) {
	// Устанавливаем заголовки для скачивания файла
	ctx.Header("Content-Disposition", "attachment; filename*=UTF-8''="+url.QueryEscape(fileName))
	ctx.Header("Access-Control-Expose-Headers", "Content-Disposition")

	// Отправляем файл
	contentType := getContentTypeByFilename(fileName)
	ctx.Data(http.StatusOK, contentType, buffer.Bytes())
}

func getContentTypeByFilename(fileName string) mimeType {

	switch path.Ext(fileName) {
	case extCsv:
		return MimeCsv
	case extXlsx:
		return MimeXlsx
	}

	return MimeBinary
}
