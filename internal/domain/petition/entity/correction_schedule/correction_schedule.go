package petition_correction_schedule_entity

import (
	"fmt"
	"time"

	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

const url = "graph/petition"

type PetitionCorrectionSchedule struct {
	ID         int `bun:"id,pk,autoincrement"`
	PetitionID int
	Petition   *petition_entity.Petition `bun:"rel:belongs-to,join:petition_id=id"`
	OperatorID int
	Operator   *employee_entity.Employee `bun:"rel:belongs-to,join:operator_id=id"`
}

// Вспомогательные методы

func (e *PetitionCorrectionSchedule) HasFiredDay() bool {

	for _, shift := range e.Petition.ScheduleShifts {
		if shift.Type != schedule.TYPE_PLANNED_SHAPSHOT {
			for _, day := range shift.Days {
				if day.IsFiredDay() {
					return true
				}
			}
		}
	}

	return false
}

func (e *PetitionCorrectionSchedule) IsExpiredByTime(timePoint time.Time) bool {

	timePointDate := timePoint.Truncate(time.Hour * 24)

	for _, shift := range e.Petition.ScheduleShifts {
		if shift.Type != schedule.TYPE_PLANNED_SHAPSHOT {
			for _, day := range shift.Days {

				// Если дата дня после текущей даты
				if day.Day.After(timePointDate) {
					return false
				}
			}
		}
	}

	return true
}

// TakePetition :: Получение основной информации заявки
func (e *PetitionCorrectionSchedule) TakePetition() *petition_entity.Petition {
	return e.Petition
}

// getEmployeeLocalRoleList :: Получение локальных ролей сотрудника в заявке
func (e *PetitionCorrectionSchedule) getEmployeeLocalRoleList(userID int) petition_entity.LocalRoleList {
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

func (e *PetitionCorrectionSchedule) GetUrl(clientDomain string) string {
	return fmt.Sprintf("%s/%s/%d", clientDomain, url, e.PetitionID)
}
