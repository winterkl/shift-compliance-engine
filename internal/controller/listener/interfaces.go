package listener

import (
	"context"

	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
)

type iPetitionCorrectionScheduleSub interface {
	iTransitionCorrectionSub
	iActionCorrectionSub
}

type iTransitionCorrectionSub interface {
	OnDeclinedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnWaitFeedbackCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnProvideFeedbackCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnWaitBossApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnBossApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnBossDeclinedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
}

type iActionCorrectionSub interface {
	OnWatcherAddedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnCommentCreatedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
	OnPerformerAssignedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error
}

type iPetitionExchangeShiftSub interface {
	iTransitionExchangeSub
	iActionExchangeSub
	iParticipateExchangeSub
}

type iTransitionExchangeSub interface {
	OnDeclinedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
	OnCanceledExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
	OnApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
}

type iActionExchangeSub interface {
	OnCommentCreatedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
	OnParticipateExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
}

type iParticipateExchangeSub interface {
	OnParticipateRefuseExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
	OnParticipateWaitBossApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
	OnParticipateApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error
}

type iPetitionPlannedActivitySub interface {
	iTransitionPlannedActivitySub
	iActionPlannedActivitySub
}

type iTransitionPlannedActivitySub interface {
	OnWaitFeedbackPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
	OnProvideFeedbackPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
	OnWaitBossApprovedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
	OnBossApprovedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
	OnBossDeclinedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
}

type iActionPlannedActivitySub interface {
	OnWatcherAddedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
	OnPerformerAssignedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error
}
