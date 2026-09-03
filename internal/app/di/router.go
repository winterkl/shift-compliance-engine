package di

import (
	v1 "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1"
)

func (c *Container) InitRouter() {
	v1.NewRouter(c.Gin(), c.RouterDeps(), c.Logger(), c.NewGatherer(), c.NewHttpMetrics())
}

func (c *Container) RouterDeps() *v1.RouterDeps {
	return &v1.RouterDeps{
		OauthUc:      c.OAuthUseCase(),
		TKTemplateUC: c.TKTemplateUseCase(),
		PetitionUC:   c.PetitionUseCase(),
		CorrectionUC: c.CorrectionScheduleUseCase(),
		ExchangeUC:   c.ExchangeShiftUseCase(),
		PlannedUC:    c.PlannedActivityUseCase(),
	}
}
