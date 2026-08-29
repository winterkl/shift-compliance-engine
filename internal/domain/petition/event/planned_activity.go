package petition_event

import (
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
)

const (
	PlannedWaitFeedback    = "plannedWaitFeedback"
	PlannedProvideFeedback = "plannedProvideFeedback"
	PlannedWaitBossApprove = "plannedWaitBossApprove"
	PlannedBossApprove     = "plannedBossApprove"
	PlannedBossDecline     = "plannedBossDecline"
	PlannedAddWatchers     = "plannedAddWatchers"
	PlannedEditPerformer   = "plannedEditPerformer"
)

type PetitionPlannedEvent struct {
	Name          string
	Planned       *entity.PetitionPlannedActivity
	EmployeeID    int
	RecipientList []int
}

func NewPlannedAddWatchersEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int,
	watcherList []int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedAddWatchers, Planned: petitionPlanned, EmployeeID: performerID, RecipientList: watcherList}
}

func NewPlannedEditPerformerEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedEditPerformer, Planned: petitionPlanned, EmployeeID: performerID}
}

func NewPlannedWaitFeedbackEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedWaitFeedback, Planned: petitionPlanned, EmployeeID: performerID}
}

func NewPlannedProvideFeedbackEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedProvideFeedback, Planned: petitionPlanned, EmployeeID: performerID}
}

func NewPlannedWaitBossApproveEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int,
	rgIDs []int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedWaitBossApprove, Planned: petitionPlanned, EmployeeID: performerID, RecipientList: rgIDs}
}

func NewPlannedBossApproveEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedBossApprove, Planned: petitionPlanned, EmployeeID: performerID}
}

func NewPlannedBossDeclineEvent(
	petitionPlanned *entity.PetitionPlannedActivity,
	performerID int) PetitionPlannedEvent {
	return PetitionPlannedEvent{Name: PlannedBossDecline, Planned: petitionPlanned, EmployeeID: performerID}
}
