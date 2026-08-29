package petition_audit

import (
	"fmt"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func NewTransitionAudit(
	petitionID,
	performerID int,
	statusID petition_entity.StatusID,
) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionTransitionPetition,
		PerformerID: performerID,
		Description: fmt.Sprintf(
			"Работа с заявкой %d, присвоен статус \"%s\"",
			petitionID,
			petition_entity.MpStatusTitle[statusID],
		),
	}
}

func NewAddWatcherAudit(petitionID, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionAddWatcher,
		PerformerID: performerID,
		Description: fmt.Sprintf("Добавлен наблюдатель к заявке %d ", petitionID),
	}
}

func NewCommentAddAudit(petitionID, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionCommentAdd,
		PerformerID: performerID,
		Description: fmt.Sprintf("Добавлен комментарий к заявке %d ", petitionID),
	}
}

func NewEditPerformerAudit(petition *petition_entity.Petition, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionEditPerformer,
		PerformerID: performerID,
		Description: fmt.Sprintf("Добавлен планировщик %s к заявке %d ", petition.Performer.Fio, petition.ID),
	}
}

func NewEditScheduleAudit(petitionID, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionPetitionEditSchedule,
		PerformerID: performerID,
		Description: fmt.Sprintf("Изменение графика в заявке %d", petitionID),
	}
}

func NewPetitionDeleteScheduleAudit(scheduleDate interface{ Format(string) string }, petitionID, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionPetitionDeleteSchedule,
		PerformerID: performerID,
		Description: fmt.Sprintf("Удаление строки с графиком [%s] в заявке %d", scheduleDate.Format(time_utils.DateLayout), petitionID),
	}
}

func NewCommentEditAudit(oldComment, newComment string, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionCommentEdit,
		PerformerID: performerID,
		Description: fmt.Sprintf("Изменение комментария: [%s] ==> [%s]", oldComment, newComment),
	}
}

func NewCommentDeleteAudit(comment string, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionCommentDelete,
		PerformerID: performerID,
		Description: fmt.Sprintf("Удаление комментария: [%s]", comment),
	}
}

func NewCreateExchangeShiftAudit(exchange *petition_exchange_shift_entity.PetitionExchangeShift, performerID int) *domain.LogEvent {
	petition := exchange.TakePetition()

	var period string
	if len(petition.ScheduleShifts) > 0 {
		period = petition.ScheduleShifts[0].GetRangeTitle()
	}
	return &domain.LogEvent{
		ActionID:    domain.ActionCreateExchangePetition,
		PerformerID: performerID,
		EmployeeID:  petition.AuthorID,
		Description: fmt.Sprintf("Создана заявка %d на период %s типа \"%s\" для %s", petition.ID, period, petition.Type.Title, exchange.Operator.Fio),
	}
}

func NewCreateCorrectionScheduleAudit(correction *petition_correction_schedule_entity.PetitionCorrectionSchedule, performerID int) *domain.LogEvent {
	var period string
	if len(correction.Petition.ScheduleShifts) > 0 {
		period = correction.Petition.ScheduleShifts[0].GetRangeTitle()
	}

	return &domain.LogEvent{
		ActionID:    domain.ActionCreatePetition,
		PerformerID: performerID,
		EmployeeID:  correction.OperatorID,
		Description: fmt.Sprintf("Создана заявка %d на период %s типа \"%s\" для %s",
			correction.PetitionID,
			period,
			correction.Petition.Type.Title,
			correction.Operator.Fio),
	}
}
