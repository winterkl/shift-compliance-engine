package metric

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

type HTTPMetrics struct {
	httpRequestResult *prometheus.CounterVec
}

func NewHTTPMetrics(registry prometheus.Registerer) *HTTPMetrics {

	m := &HTTPMetrics{
		httpRequestResult: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "wfm_http_request_result",
			},
			[]string{
				labelPath,
				labelMethod,
				labelStatusCode,
			},
		),
	}

	registry.MustRegister(m.httpRequestResult)

	return m
}

// ObserveRequest — универсальный метод, который можно вызвать из любого фреймворка.
// Важно: path должен быть шаблоном маршрута (например, /user/:id), а не реальным URL.
func (m *HTTPMetrics) ObserveRequest(method, path string, statusCode int) {
	m.httpRequestResult.With(prometheus.Labels{
		labelPath:       path,
		labelMethod:     method,
		labelStatusCode: strconv.Itoa(statusCode),
	}).Inc()
}
