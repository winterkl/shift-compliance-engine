package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/metric"
)

// HTTPMetricsMiddleware принимает независимый от фреймворка объект метрик
func RequestProvider(m *metric.HTTPMetrics) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		// Выполняем запрос
		ctx.Next()

		// Получаем статус
		statusCode := ctx.Writer.Status()

		// Получаем шаблон пути (например /api/v1/user/:id), а не /api/v1/user/1
		// Это критически важно для предотвращения cardinality explosion!
		path := ctx.FullPath()

		// Передаем данные в абстрактный сборщик
		m.ObserveRequest(ctx.Request.Method, path, statusCode)
	}
}
