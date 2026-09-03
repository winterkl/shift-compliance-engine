package di

import (
	"github.com/winterkl/shift-compliance-engine/internal/controller/listener"
	correction_schedule_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/correction_schedule"
	exchange_shift_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/exchange_shift"
	planned_activity_subscriber "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/planned_activity"
)

func (c *Container) InitListeners() {
	listener.NewListener(c.Dispatcher(), *c.Subscribers(), c.Logger())
}

func (c *Container) PetitionCorrectionScheduleSubscriber() *correction_schedule_subscriber.PetitionCorrectionScheduleSubscriber {
	if c.petitionCorrectionScheduleSubscriber == nil {
		c.petitionCorrectionScheduleSubscriber = correction_schedule_subscriber.New(
			c.PetitionRepo(),
			c.Notifier(),
			c.SMTPClient(),
			c.TKTemplateRepo(),
			c.Config().Client.Domain,
		)
	}

	return c.petitionCorrectionScheduleSubscriber
}

func (c *Container) PetitionExchangeShiftSubscriber() *exchange_shift_subscriber.PetitionExchangeShiftSubscriber {
	if c.petitionExchangeShiftSubscriber == nil {
		c.petitionExchangeShiftSubscriber = exchange_shift_subscriber.New(
			c.PetitionRepo(),
			c.Notifier(),
			c.SMTPClient(),
			c.TKTemplateRepo(),
			c.PetitionRepo(),
			c.Config().Client.Domain,
		)
	}

	return c.petitionExchangeShiftSubscriber
}

func (c *Container) PetitionPlannedActivitySubscriber() *planned_activity_subscriber.PetitionPlannedSubscriber {
	if c.petitionPlannedActivitySubscriber == nil {
		c.petitionPlannedActivitySubscriber = planned_activity_subscriber.New(
			c.PetitionRepo(),
			c.Notifier(),
			c.SMTPClient(),
			c.TKTemplateRepo(),
			c.Config().Client.Domain,
		)
	}

	return c.petitionPlannedActivitySubscriber
}

func (c *Container) Subscribers() *listener.Subscribers {
	return &listener.Subscribers{
		PetitionCorrectionScheduleSubscriber: c.PetitionCorrectionScheduleSubscriber(),
		PetitionExchangeShiftSubscriber:      c.PetitionExchangeShiftSubscriber(),
		PetitionPlannedActivitySubscriber:    c.PetitionPlannedActivitySubscriber(),
	}
}
