package listener

import (
	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
)

type Subscribers struct {
	PetitionCorrectionScheduleSubscriber iPetitionCorrectionScheduleSub
	PetitionExchangeShiftSubscriber      iPetitionExchangeShiftSub
	PetitionPlannedActivitySubscriber    iPetitionPlannedActivitySub
}

type Listener struct {
	dispatcher *bell.Events
	logger     domain.Logger
}

func NewListener(dispatcher *bell.Events, subscribers Subscribers, logger domain.Logger) {
	newPetitionCorrectionScheduleListener(dispatcher, subscribers.PetitionCorrectionScheduleSubscriber, logger)
	newPetitionExchangeShiftListener(dispatcher, subscribers.PetitionExchangeShiftSubscriber, logger)
	newPetitionPlannedActivityListener(dispatcher, subscribers.PetitionPlannedActivitySubscriber, logger)
}
