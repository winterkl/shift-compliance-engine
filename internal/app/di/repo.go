package di

import (
	petition_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/petition"
	schedule_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/schedule"
	tk_template_repo "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/tk_template"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
)

func (c *Container) ScheduleWorkShiftRepo() *schedule_repo.WorkShiftRepository {
	if c.scheduleWorkShiftRepo == nil {
		c.scheduleWorkShiftRepo = schedule_repo.NewWorkShiftRepository(c.DB(), trmbun.DefaultCtxGetter)
	}

	return c.scheduleWorkShiftRepo
}

func (c *Container) ScheduleShiftDayRepo() *schedule_repo.ShiftDayRepository {
	if c.scheduleShiftDayRepo == nil {
		c.scheduleShiftDayRepo = schedule_repo.NewShiftDayRepository(c.DB(), trmbun.DefaultCtxGetter, c.ScheduleWorkShiftRepo())
	}

	return c.scheduleShiftDayRepo
}

func (c *Container) ScheduleShiftRepo() *schedule_repo.ShiftRepository {
	if c.scheduleShiftRepo == nil {
		c.scheduleShiftRepo = schedule_repo.NewShiftRepository(c.DB(), trmbun.DefaultCtxGetter, c.ScheduleShiftDayRepo())
	}

	return c.scheduleShiftRepo
}

func (c *Container) TKTemplateRepo() *tk_template_repo.Repository {
	if c.tkTemplateRepo == nil {
		c.tkTemplateRepo = tk_template_repo.New(c.DB(), trmbun.DefaultCtxGetter)
	}

	return c.tkTemplateRepo
}

func (c *Container) PetitionRepo() *petition_repo.Repository {
	if c.petitionRepo == nil {
		c.petitionRepo = petition_repo.New(
			c.DB(),
			trmbun.DefaultCtxGetter,
			c.TKTemplateRepo(),
		)
	}

	return c.petitionRepo
}

func (c *Container) AuditRepo() *petition_repo.AuditRepository {
	if c.auditRepo == nil {
		c.auditRepo = petition_repo.NewAuditRepository(c.DB(), trmbun.DefaultCtxGetter)
	}

	return c.auditRepo
}
