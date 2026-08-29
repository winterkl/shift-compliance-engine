package middleware

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
)

const (
	ctxKeyBody = "REQUEST_BODY"
	ctxKeyUser = "user"
)

const (
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"
)

func PrepareBody() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		// Проверяем, что запрос передает JSON (игнорируем загрузку файлов/картинок)
		contentType := ctx.GetHeader(contentTypeHeader)
		if !strings.Contains(contentType, contentTypeJSON) {
			return
		}

		// Считываем и сохраняем в буфер тело запроса
		bodyData, _ := ctx.GetRawData()
		ctx.Set(ctxKeyBody, bodyData)

		// Восстанавливаем непустое тело запроса
		// Чтобы его можно было считать в основном обработчике
		if len(bodyData) > 0 {
			ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyData))
		}
	}
}

func Logger(logger domain.Logger) gin.HandlerFunc {

	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {

		if param.Latency > time.Minute {
			param.Latency = param.Latency.Truncate(time.Second)
		}

		if param.StatusCode >= http.StatusInternalServerError {

			errMsg := strings.TrimSuffix(param.ErrorMessage, "\n")

			var userID int
			if user, ok := param.Keys[ctxKeyUser].(domain.UserIdentity); ok {
				userID = user.ID
			}

			var payload string
			if data, ok := param.Keys[ctxKeyBody].([]byte); ok {
				payload = string(data)
			}

			logger.Error("HTTP 5xx",
				slog.String("method", param.Method),
				slog.String("path", param.Path),
				slog.String("error", errMsg),
				slog.String("payload", payload),
				slog.Int("status", param.StatusCode),
				slog.String("latency", param.Latency.String()),
				slog.Int("user_id", userID),
				slog.String("ip", param.ClientIP),
			)
		}

		statusColor := param.StatusCodeColor()
		methodColor := param.MethodColor()
		resetColor := param.ResetColor()

		return fmt.Sprintf("[WFM-ENGINE] %v |%s %3d %s| %13v | %15s |%s %-7s %s %#v\n",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			statusColor, param.StatusCode, resetColor,
			param.Latency,
			param.ClientIP,
			methodColor, param.Method, resetColor,
			param.Path,
		)
	})

}
