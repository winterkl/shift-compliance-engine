package petition_exchange_shift_entity

import (
	"fmt"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"

	"github.com/uptrace/bun"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

const url = "graph/exchange-petition"

// StatusID :: Статусы отклика
type StatusID = int

const (
	WaitExchangeStatus     StatusID = 1
	CancelExchangeStatus   StatusID = 2
	RefusedExchangeStatus  StatusID = 3
	AcceptedExchangeStatus StatusID = 4
)

var MpStatuses = map[StatusID]string{
	WaitExchangeStatus:     "Ожидает обмена",
	CancelExchangeStatus:   "Отменено",
	RefusedExchangeStatus:  "Отказано",
	AcceptedExchangeStatus: "Согласованно",
}

var BadExchangeStatuses = []int{CancelExchangeStatus, RefusedExchangeStatus}

var MpChangeToTitleByParticipateStatus = map[StatusID]string{
	CancelExchangeStatus:   "Отменил отклик",
	RefusedExchangeStatus:  "Отклонил отклик %s",
	AcceptedExchangeStatus: "Принял отклик %s",
}

var settingsParamPetitionStatus = map[project_entity.SettingsParamID]int{
	project_entity.AutoExchangeParam:       petition_entity.StatusApproved,
	project_entity.ManagerInvolvementParam: petition_entity.StatusWaitingBossApprove,
}

type PetitionExchangeShift struct {
	ID                   int `bun:"id,pk,autoincrement"`
	PetitionID           int
	Petition             *petition_entity.Petition `bun:"rel:belongs-to,join:petition_id=id"`
	OperatorID           int
	Operator             *employee_entity.Employee       `bun:"rel:belongs-to,join:operator_id=id"`
	ExchangeParticipants []*PetitionExchangeParticipants `bun:"rel:has-many,join:id=exchange_shift_id"`
}

type PetitionExchangeParticipants struct {
	bun.BaseModel   `bun:"table:petition_exchange_participants"`
	ID              int `bun:"id,pk,autoincrement"`
	ExchangeShiftID int
	ExchangeShift   *PetitionExchangeShift `bun:"rel:belongs-to,join:exchange_shift_id=id"`
	ScheduleShiftID int
	ScheduleShift   *schedule_entity.ScheduleShift `bun:"rel:belongs-to,join:schedule_shift_id=id"`
	StatusID        StatusID
}

// Вспомогательные методы

// TakePetition :: Получение основной информации заявки
func (e *PetitionExchangeShift) TakePetition() *petition_entity.Petition {
	return e.Petition
}

// getEmployeeLocalRoleList :: Получение локальных ролей сотрудника в заявке
func (e *PetitionExchangeShift) getEmployeeLocalRoleList(userID int) petition_entity.LocalRoleList {
	localRoleList := e.Petition.GetEmployeeLocalRoleList(userID)

	if e.OperatorID == userID {
		localRoleList = append(localRoleList, petition_entity.RoleOperator)
	}

	// Если у оператора нет локальных ролей, то считаем его "другой"
	if len(localRoleList) == 0 {
		localRoleList = petition_entity.LocalRoleList{petition_entity.RoleOther}
	}

	return localRoleList
}

func (e *PetitionExchangeShift) GetUrl(clientDomain string) string {
	return fmt.Sprintf("%s/%s/%d", clientDomain, url, e.PetitionID)
}

func (e *PetitionExchangeShift) GetAuthorExchangeShift() *schedule_entity.ScheduleShift {
	petition := e.TakePetition()

	return petition.ScheduleShifts[0]
}

func (e *PetitionExchangeShift) GetAuthorExchangeDay() *schedule_entity.ScheduleShiftDay {
	authorShift := e.GetAuthorExchangeShift()
	if authorShift == nil {
		return nil
	}

	if len(authorShift.Days) == 0 {
		return nil
	}
	return authorShift.Days[0]
}

func (e *PetitionExchangeShift) GetExchangeScheduleShiftDay(employeeID int) *schedule_entity.ScheduleShiftDay {

	for _, participant := range e.ExchangeParticipants {
		if participant.ScheduleShift.EmployeeID == employeeID {
			return participant.ScheduleShift.Days[0]
		}
	}

	authorDay := e.GetAuthorExchangeDay()
	if authorDay == nil {
		return nil
	}

	return authorDay
}

func (e *PetitionExchangeShift) GetExchangeParticipantAcceptedShift() *schedule_entity.ScheduleShift {
	for ix := range e.ExchangeParticipants {
		if e.ExchangeParticipants[ix].StatusID == AcceptedExchangeStatus {
			return e.ExchangeParticipants[ix].ScheduleShift
		}
	}

	return nil
}

func (e *PetitionExchangeShift) CancelParticipants() {
	for ix := range e.ExchangeParticipants {
		if e.ExchangeParticipants[ix].StatusID == WaitExchangeStatus {
			e.ExchangeParticipants[ix].StatusID = CancelExchangeStatus
		}
	}
}

func (e *PetitionExchangeShift) AddParticipant(scheduleShiftID int) *PetitionExchangeParticipants {
	participant := &PetitionExchangeParticipants{
		ExchangeShiftID: e.ID,
		ScheduleShiftID: scheduleShiftID,
		StatusID:        WaitExchangeStatus,
	}

	e.ExchangeParticipants = append(e.ExchangeParticipants, participant)

	return participant
}

func (e *PetitionExchangeShift) GetParticipateByID(partID int) *PetitionExchangeParticipants {
	for ix := range e.ExchangeParticipants {
		if e.ExchangeParticipants[ix].ID == partID {
			return e.ExchangeParticipants[ix]
		}
	}

	return nil
}

func (e *PetitionExchangeShift) SetParticipateStatus(partID, statusID int) {
	for ix := range e.ExchangeParticipants {
		if e.ExchangeParticipants[ix].ID == partID {
			e.ExchangeParticipants[ix].StatusID = statusID
		}
	}
}

func (e *PetitionExchangeShift) GetRgIDs() []int {
	var rgIDs []int

	authorShift := e.GetAuthorExchangeShift()
	if authorShift == nil {
		return rgIDs
	}

	for _, er := range authorShift.Project.EmployeeRoles {
		if er.IsRg() {
			rgIDs = append(rgIDs, er.EmployeeID)
		}
	}

	operatorShift := e.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return rgIDs
	}

	if operatorShift.Project.ID != authorShift.Project.ID {
		for _, er := range operatorShift.Project.EmployeeRoles {
			if er.IsRg() {
				rgIDs = append(rgIDs, er.EmployeeID)
			}
		}
	}

	return rgIDs
}

// GetAcceptParticipatePetitionStatus проверка на параметры обмена сменами проектов, для получения статуса в нужный
// переход заявки
func (e *PetitionExchangeShift) GetAcceptParticipatePetitionStatus() int {

	authorShift := e.GetAuthorExchangeShift()
	if authorShift == nil {
		return petition_entity.StatusWaitingBossApprove
	}

	operatorShift := e.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return petition_entity.StatusWaitingBossApprove
	}
	if authorShift.ProjectID != operatorShift.ProjectID {
		return petition_entity.StatusWaitingBossApprove
	}

	durationParam := authorShift.Project.GetProjectSettingsExchangeParam(project_entity.ShiftDuration, e.IsDurationMatch())
	periodParam := authorShift.Project.GetProjectSettingsExchangeParam(project_entity.WorkingPeriod, e.IsPeriodMatch())

	if durationParam != periodParam {
		return petition_entity.StatusWaitingBossApprove
	}

	return settingsParamPetitionStatus[durationParam]
}

func (e *PetitionExchangeShift) IsDurationMatch() *bool {

	authorDay := e.GetAuthorExchangeDay()
	if authorDay == nil {
		return nil
	}

	operatorDay := e.getExchangeParticipantAcceptedDay()
	if operatorDay == nil {
		return nil
	}

	return new(authorDay.GetDuration() == operatorDay.GetDuration())
}

func (e *PetitionExchangeShift) IsPeriodMatch() *bool {

	authorDay := e.GetAuthorExchangeDay()
	if authorDay == nil {
		return nil
	}

	operatorDay := e.getExchangeParticipantAcceptedDay()
	if operatorDay == nil {
		return nil
	}

	var match *bool
	if authorDay.DayTypeID != schedule_entity.DayTypeWorkID {
		if authorDay.DayTypeID == operatorDay.DayTypeID {
			return new(true)
		}
	}
	for _, pws := range operatorDay.WorkShifts {
		for _, aws := range authorDay.WorkShifts {
			if schedule_entity.CompareWorkShifts(*pws, *aws) {
				match = new(true)
				break
			}
		}
	}

	return match
}

func (e *PetitionExchangeShift) getExchangeParticipantAcceptedDay() *schedule_entity.ScheduleShiftDay {
	operatorShift := e.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return nil
	}

	if len(operatorShift.Days) == 0 {
		return nil
	}
	return operatorShift.Days[0]
}
