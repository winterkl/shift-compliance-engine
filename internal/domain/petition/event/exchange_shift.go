package petition_event

import (
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
)

const (
	ExchangeDecline                    = "esDecline"
	ExchangeCancel                     = "esCancel"
	ExchangeApprove                    = "esApprove"
	ExchangeAddComment                 = "esAddComment"
	ExchangeParticipate                = "esParticipate"
	ExchangeParticipateRefuse          = "esParticipateRefuse"
	ExchangeParticipateApprove         = "esParticipateApprove"
	ExchangeParticipateWaitBossApprove = "esParticipateWaitBossApprove"
)

type PetitionExchangeShiftEvent struct {
	Name          string
	ExchangeShift *petition_exchange_shift_entity.PetitionExchangeShift
	EmployeeID    int
	RecipientList []int
}

func NewExchangeAddCommentEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	performerID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeAddComment, ExchangeShift: petitionExchangeSchedule, EmployeeID: performerID}
}

func NewExchangeCancelEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	performerID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeCancel, ExchangeShift: petitionExchangeSchedule, EmployeeID: performerID}
}

func NewExchangeDeclineEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	performerID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeDecline, ExchangeShift: petitionExchangeSchedule, EmployeeID: performerID}
}

func NewExchangeApproveEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	performerID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeApprove, ExchangeShift: petitionExchangeSchedule, EmployeeID: performerID}
}

func NewExchangeParticipateEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	performerID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeParticipate, ExchangeShift: petitionExchangeSchedule, EmployeeID: performerID}
}

func NewExchangeParticipateRefuseEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	partEmployeeID int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeParticipateRefuse, ExchangeShift: petitionExchangeSchedule, EmployeeID: partEmployeeID}
}

func NewExchangeParticipateApproveEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	recipientIDs []int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeParticipateApprove, ExchangeShift: petitionExchangeSchedule, RecipientList: recipientIDs}
}

func NewExchangeParticipateWaitBossApproveEvent(
	petitionExchangeSchedule *petition_exchange_shift_entity.PetitionExchangeShift,
	recipientIDs []int) PetitionExchangeShiftEvent {
	return PetitionExchangeShiftEvent{Name: ExchangeParticipateWaitBossApprove, ExchangeShift: petitionExchangeSchedule, RecipientList: recipientIDs}
}
