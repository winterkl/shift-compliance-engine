package di

import (
	tk_template_router "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/tk_template"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	petition_correction_schedule_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/correction_schedule"
	petition_exchange_shift_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/exchange_shift"
	petition_planned_activity_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase/planned_activity"
	tk_template_uc "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/usecase"
	tk_template_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/tk_template"
	oauth_api "github.com/winterkl/shift-compliance-engine/internal/infrastructure/webapi/oauthapi"
)

func (c *Container) TKTemplateUseCase() tk_template_router.ITKTemplateUC {
	if c.tkTemplateUseCase == nil {
		c.tkTemplateUseCase = tk_template_uc.New(
			c.TKTemplateRepo(),
			tk_template_repo.NewEmployeeRepository(c.TKTemplateRepo()),
			c.TransactionManager(),
			c.AuditRepo(),
			c.Logger(),
		)
	}

	return c.tkTemplateUseCase
}

func (c *Container) OAuthUseCase() domain.OAuth {
	if c.oauthUc == nil {
		c.oauthUc = oauth_api.New(
			c.cfg.Oauth.Host,
			c.cfg.Oauth.ClientID,
			c.cfg.Oauth.Secret,
			c.cfg.Oauth.Scopes,
			c.TKTemplateRepo(),
		)
	}

	return c.oauthUc
}

func (c *Container) PetitionUseCase() *petition_usecase.UseCase {
	if c.petitionUseCase == nil {
		c.petitionUseCase = petition_usecase.New(
			c.TransactionManager(),
			c.PetitionRepo(),
			c.AuditRepo(),
		)
	}

	return c.petitionUseCase
}

func (c *Container) CorrectionScheduleUseCase() *petition_correction_schedule_usecase.UseCase {
	if c.correctionScheduleUseCase == nil {
		c.correctionScheduleUseCase = petition_correction_schedule_usecase.New(
			c.PetitionRepo(),
			c.ScheduleShiftRepo(),
			c.ScheduleShiftDayRepo(),
			c.TKTemplateRepo(),
			c.PetitionUseCase(),
			c.TransactionManager(),
			c.AuditRepo(),
			c.Dispatcher(),
			c.TKTemplateService(),
			c.Logger(),
			c.Config().Client.Domain,
		)
	}

	return c.correctionScheduleUseCase
}

func (c *Container) ExchangeShiftUseCase() *petition_exchange_shift_usecase.UseCase {
	if c.exchangeShiftUseCase == nil {
		c.exchangeShiftUseCase = petition_exchange_shift_usecase.New(
			c.PetitionRepo(),
			c.ScheduleShiftRepo(),
			c.ScheduleShiftDayRepo(),
			c.TKTemplateRepo(),
			c.PetitionRepo(),
			c.PetitionUseCase(),
			c.TransactionManager(),
			c.AuditRepo(),
			c.Dispatcher(),
			c.Logger(),
			c.Config().Client.Domain,
		)
	}

	return c.exchangeShiftUseCase
}

func (c *Container) PlannedActivityUseCase() *petition_planned_activity_usecase.UseCase {
	if c.plannedActivityUseCase == nil {
		c.plannedActivityUseCase = petition_planned_activity_usecase.New(
			c.PetitionRepo(),
			c.ScheduleShiftDayRepo(),
			c.TKTemplateRepo(),
			c.ScheduleWorkShiftRepo(),
			c.PetitionUseCase(),
			c.TransactionManager(),
			c.AuditRepo(),
			c.Dispatcher(),
			c.Logger(),
			c.Config().Client.Domain,
		)
	}

	return c.plannedActivityUseCase
}
