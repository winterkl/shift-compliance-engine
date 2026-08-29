package listener

import (
	"context"

	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
)

type petitionExchangeShiftListener struct {
	Listener
	exchangeSub iPetitionExchangeShiftSub
	logger      domain.Logger
}

func newPetitionExchangeShiftListener(
	dispatcher *bell.Events,
	exchangeSub iPetitionExchangeShiftSub,
	logger domain.Logger) {
	l := petitionExchangeShiftListener{
		Listener: Listener{
			dispatcher: dispatcher,
		},
		exchangeSub: exchangeSub,
		logger:      logger,
	}

	// Transition
	l.dispatcher.Listen(petition_event.ExchangeDecline, l.handleExchangeDeclineEvent())
	l.dispatcher.Listen(petition_event.ExchangeCancel, l.handleExchangeCancelEvent())
	l.dispatcher.Listen(petition_event.ExchangeApprove, l.handleExchangeApprovedEvent())
	// Action
	l.dispatcher.Listen(petition_event.ExchangeAddComment, l.handleExchangeAddCommentEvent())
	l.dispatcher.Listen(petition_event.ExchangeParticipate, l.handleExchangeParticipateEvent())
	// Participate
	l.dispatcher.Listen(petition_event.ExchangeParticipateRefuse, l.handleExchangeParticipateRefuseEvent())
	l.dispatcher.Listen(petition_event.ExchangeParticipateApprove, l.handleExchangeParticipateApproveEvent())
	l.dispatcher.Listen(petition_event.ExchangeParticipateWaitBossApprove, l.handleExchangeParticipateWaitBossApproveEvent())
}

func (listener *petitionExchangeShiftListener) handleExchangeDeclineEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnDeclinedExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeCancelEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnCanceledExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeApprovedEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnApprovedExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeAddCommentEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnCommentCreatedExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeParticipateEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnParticipateExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeParticipateRefuseEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnParticipateRefuseExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeParticipateWaitBossApproveEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnParticipateWaitBossApprovedExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}

func (listener *petitionExchangeShiftListener) handleExchangeParticipateApproveEvent() func(message bell.Message) {
	return func(message bell.Message) {
		event := message.(petition_event.PetitionExchangeShiftEvent)
		if err := listener.exchangeSub.OnParticipateApprovedExchange(context.Background(), event); err != nil {
			listener.logger.Error(err.Error())
		}
	}
}
