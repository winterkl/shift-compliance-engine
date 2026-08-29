package listener

import (
	"context"

	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
)

type petitionCorrectionScheduleListener struct {
	Listener
	correctionSub iPetitionCorrectionScheduleSub
	logger        domain.Logger
}

func newPetitionCorrectionScheduleListener(
	dispatcher *bell.Events,
	correctionSub iPetitionCorrectionScheduleSub,
	logger domain.Logger) {
	l := petitionCorrectionScheduleListener{
		Listener: Listener{
			dispatcher: dispatcher,
		},
		correctionSub: correctionSub,
		logger:        logger,
	}

	// Transition
	l.dispatcher.Listen(petition_event.CorrectionDecline, l.handleCorrectionDeclineEvent())
	l.dispatcher.Listen(petition_event.CorrectionWaitFeedback, l.handleCorrectionWaitFeedbackEvent())
	l.dispatcher.Listen(petition_event.CorrectionProvideFeedback, l.handleCorrectionProvideFeedbackEvent())
	l.dispatcher.Listen(petition_event.CorrectionWaitBossApprove, l.handleCorrectionWaitBossApprovedEvent())
	l.dispatcher.Listen(petition_event.CorrectionBossApprove, l.handleCorrectionBossApprovedEvent())
	l.dispatcher.Listen(petition_event.CorrectionBossDecline, l.handleCorrectionBossDeclinedEvent())
	l.dispatcher.Listen(petition_event.CorrectionApprove, l.handleCorrectionApprovedEvent())
	// Action
	l.dispatcher.Listen(petition_event.CorrectionAddWatchers, l.handleCorrectionAddWatchersEvent())
	l.dispatcher.Listen(petition_event.CorrectionAddComment, l.handleCorrectionAddCommentEvent())
	l.dispatcher.Listen(petition_event.CorrectionEditPerformer, l.handleCorrectionEditPerformerEvent())
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionDeclineEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnDeclinedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionWaitFeedbackEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnWaitFeedbackCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionProvideFeedbackEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnProvideFeedbackCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionWaitBossApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnWaitBossApprovedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionBossApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnBossApprovedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionBossDeclinedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnBossDeclinedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnApprovedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionAddWatchersEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnWatcherAddedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionAddCommentEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnCommentCreatedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionCorrectionScheduleListener) handleCorrectionEditPerformerEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionCorrectionScheduleEvent)
		if err := listener.correctionSub.OnPerformerAssignedCorrection(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}
