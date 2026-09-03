package di

import (
	"github.com/gin-gonic/gin"
	"github.com/nuttech/bell/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/winterkl/shift-compliance-engine/config"
	tk_template_router "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/tk_template"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	correction_schedule_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/correction_schedule"
	exchange_shift_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/exchange_shift"
	planned_activity_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/planned_activity"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	petition_correction_schedule_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/correction_schedule"
	petition_exchange_shift_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/exchange_shift"
	petition_planned_activity_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/planned_activity"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	petition_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/petition"
	schedule_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/schedule"
	tk_template_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/tk_template"
	"github.com/winterkl/shift-compliance-engine/internal/metric"
	"github.com/winterkl/shift-compliance-engine/pkg/email"
	"github.com/winterkl/shift-compliance-engine/pkg/httpserver"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/transliterator"
)

type Container struct {
	cfg *config.Config
	infra
	service
	repo
	uc
	subscriber
	metrics
}

type infra struct {
	db         *postgres.Postgres
	handler    *gin.Engine
	httpserver *httpserver.Server
	notifier   domain.Notifier
	logger     domain.Logger
	smtpClient *email.SmtpClient
	dispatcher *bell.Events
	trManager  domain.TransactionManager
	trans      *transliterator.Transliterator
}

type service struct {
	tkTemplateService *tk_template_service.TKTemplateService
}

type repo struct {
	scheduleWorkShiftRepo *schedule_repo.WorkShiftRepository
	scheduleShiftDayRepo  *schedule_repo.ShiftDayRepository
	scheduleShiftRepo     *schedule_repo.ShiftRepository
	tkTemplateRepo        *tk_template_repo.Repository
	petitionRepo          *petition_repo.Repository
	auditRepo             *petition_repo.AuditRepository
}

type uc struct {
	tkTemplateUseCase         tk_template_router.ITKTemplateUC
	oauthUc                   domain.OAuth
	petitionUseCase           *petition_usecase.UseCase
	correctionScheduleUseCase *petition_correction_schedule_usecase.UseCase
	exchangeShiftUseCase      *petition_exchange_shift_usecase.UseCase
	plannedActivityUseCase    *petition_planned_activity_usecase.UseCase
}

type subscriber struct {
	petitionCorrectionScheduleSubscriber *correction_schedule_subscriber.PetitionCorrectionScheduleSubscriber
	petitionExchangeShiftSubscriber      *exchange_shift_subscriber.PetitionExchangeShiftSubscriber
	petitionPlannedActivitySubscriber    *planned_activity_subscriber.PetitionPlannedSubscriber
}

type metrics struct {
	gatherer   prometheus.Gatherer
	registerer prometheus.Registerer
	http       *metric.HTTPMetrics
}

func New(cfg *config.Config) *Container {
	return &Container{
		cfg: cfg,
	}
}

func (c *Container) Config() *config.Config {
	return c.cfg
}
