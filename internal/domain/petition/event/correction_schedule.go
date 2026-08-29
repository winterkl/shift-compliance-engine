package petition_event

import (
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
)

const (
	CorrectionDecline         = "csDecline"
	CorrectionWaitFeedback    = "csWaitFeedback"
	CorrectionProvideFeedback = "csProvideFeedback"
	CorrectionWaitBossApprove = "csWaitBossApprove"
	CorrectionBossApprove     = "csBossApprove"
	CorrectionBossDecline     = "csBossDecline"
	CorrectionApprove         = "csApprove"
	CorrectionAddWatchers     = "csAddWatchers"
	CorrectionAddComment      = "csAddComment"
	CorrectionEditPerformer   = "csEditPerformer"
)

type PetitionCorrectionScheduleEvent struct {
	Name               string
	CorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule
	EmployeeID         int
	RecipientList      []int
}

func NewCorrectionDeclineEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionDecline, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionWaitFeedbackEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionWaitFeedback, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionProvideFeedbackEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionProvideFeedback, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionWaitBossApproveEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionWaitBossApprove, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionBossApproveEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionBossApprove, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionBossDeclineEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionBossDecline, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionApproveEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionApprove, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionAddWatchersEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int,
	watcherList []int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionAddWatchers, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID, RecipientList: watcherList}
}

func NewCorrectionAddCommentEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionAddComment, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}

func NewCorrectionEditPerformerEvent(
	petitionCorrectionSchedule *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	performerID int) PetitionCorrectionScheduleEvent {
	return PetitionCorrectionScheduleEvent{Name: CorrectionEditPerformer, CorrectionSchedule: petitionCorrectionSchedule, EmployeeID: performerID}
}
