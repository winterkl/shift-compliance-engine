package listener

import (
	"context"

	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
)

type petitionPlannedActivityListener struct {
	Listener
	plannedActivitySub iPetitionPlannedActivitySub
	logger             domain.Logger
}

func newPetitionPlannedActivityListener(
	dispatcher *bell.Events,
	plannedActivitySub iPetitionPlannedActivitySub,
	logger domain.Logger) {
	l := petitionPlannedActivityListener{
		Listener: Listener{
			dispatcher: dispatcher,
		},
		plannedActivitySub: plannedActivitySub,
		logger:             logger,
	}

	// Transition
	l.dispatcher.Listen(petition_event.PlannedWaitFeedback, l.handlePlannedWaitFeedbackEvent())
	l.dispatcher.Listen(petition_event.PlannedProvideFeedback, l.handlePlannedProvideFeedbackEvent())
	l.dispatcher.Listen(petition_event.PlannedWaitBossApprove, l.handlePlannedWaitBossApprovedEvent())
	l.dispatcher.Listen(petition_event.PlannedBossApprove, l.handlePlannedBossApprovedEvent())
	l.dispatcher.Listen(petition_event.PlannedBossDecline, l.handlePlannedBossDeclinedEvent())
	// Action
	l.dispatcher.Listen(petition_event.PlannedAddWatchers, l.handlePlannedAddWatchersEvent())
	l.dispatcher.Listen(petition_event.PlannedEditPerformer, l.handlePlannedEditPerformerEvent())
}

func (listener *petitionPlannedActivityListener) handlePlannedWaitFeedbackEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnWaitFeedbackPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedProvideFeedbackEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnProvideFeedbackPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedWaitBossApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnWaitBossApprovedPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedBossApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnBossApprovedPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedBossDeclinedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnBossDeclinedPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedAddWatchersEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnWatcherAddedPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionPlannedActivityListener) handlePlannedEditPerformerEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionPlannedEvent)
		if err := listener.plannedActivitySub.OnPerformerAssignedPlanned(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}
