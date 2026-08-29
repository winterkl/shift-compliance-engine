package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	petition_router "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/petition"
	tk_template_router "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/tk_template"
	"github.com/winterkl/shift-compliance-engine/internal/controller/middleware"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	"github.com/winterkl/shift-compliance-engine/internal/metric"
)

type RouterDeps struct {
	OauthUc      domain.OAuth
	TKTemplateUC tk_template_router.ITKTemplateUC
	PetitionUC   petition_router.IPetitionUseCase
	CorrectionUC petition_router.ICorrectionScheduleUseCase
	ExchangeUC   petition_router.IExchangeShiftUseCase
	PlannedUC    petition_router.IPlannedActivityUseCase
}

func NewRouter(handler *gin.Engine, uc *RouterDeps, logger domain.Logger, reg prometheus.Gatherer, httpMetrics *metric.HTTPMetrics) {
	handler.Use(middleware.Logger(logger))
	handler.Use(gin.CustomRecovery(middleware.Recovery))
	handler.Use(middleware.InitCors("Authorization"))

	handler.GET("/metrics", gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))
	handler.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	h := handler.Group("v1")

	tokenValidator := middleware.ValidToken(uc.OauthUc)
	requestProvider := middleware.RequestProvider(httpMetrics)
	bodyPreparer := middleware.PrepareBody()

	h.Use(requestProvider, tokenValidator, bodyPreparer)
	{
		tk_template_router.New(h, uc.TKTemplateUC)
		petition_router.New(h, uc.PetitionUC, uc.CorrectionUC, uc.ExchangeUC, uc.PlannedUC)
	}
}
