package petition_planned_activity_entity

import (
	"fmt"
	"time"

	"github.com/uptrace/bun"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
)

var NotCancellablePlannedActivityStatuses = []int{
	petition_entity.StatusDelayed,
	petition_entity.StatusInProgress,
	petition_entity.StatusApproved,
	petition_entity.StatusCanceled,
	petition_entity.StatusDeclined,
}

const url = "graph/planned-activity"

type PetitionPlannedActivity struct {
	bun.BaseModel         `bun:"table:petition_planned_activities"`
	ID                    int `bun:"id,pk,autoincrement"`
	PetitionID            int
	Petition              *petition_entity.Petition       `bun:"rel:belongs-to,join:petition_id=id"`
	PlannedActivityEvents []*PetitionPlannedActivityEvent `bun:"rel:has-many,join:id=planned_activity_id"`
}

type PetitionPlannedActivityEvent struct {
	ID                int `bun:"id,pk,autoincrement"`
	PlannedActivityID int
	PlannedActivity   *PetitionPlannedActivity `bun:"rel:belongs-to,join:planned_activity_id=id"`
	Begin             time.Time
	End               time.Time
	EventTypeID       int
	EventType         *schedule_entity.ScheduleEventType `bun:"rel:belongs-to,join:event_type_id=id"`
	Employees         []*employee_entity.Employee        `bun:"m2m:petition_planned_activity_employees,join:PetitionPlannedActivityEvent=Employee"`
}

// Вспомогательные методы

func (e *PetitionPlannedActivity) SetIDToEntities() []*PetitionPlannedActivityEvent {
	for ix := range e.PlannedActivityEvents {
		e.PlannedActivityEvents[ix].PlannedActivityID = e.ID
	}

	return e.PlannedActivityEvents
}

// TakePetition :: Получение основной информации заявки
func (e *PetitionPlannedActivity) TakePetition() *petition_entity.Petition {
	return e.Petition
}

// getEmployeeLocalRoleList :: Получение локальных ролей сотрудника в заявке
func (e *PetitionPlannedActivity) getEmployeeLocalRoleList(userID int) petition_entity.LocalRoleList {
	localRoleList := e.Petition.GetEmployeeLocalRoleList(userID)

	for ix := range e.PlannedActivityEvents {
		for jx := range e.PlannedActivityEvents[ix].Employees {
			if e.PlannedActivityEvents[ix].Employees[jx].ID == userID {
				localRoleList = append(localRoleList, petition_entity.RoleOperator)
			}
		}
	}

	// Если у оператора нет локальных ролей, то считаем его "другой"
	if len(localRoleList) == 0 {
		localRoleList = petition_entity.LocalRoleList{petition_entity.RoleOther}
	}

	return localRoleList
}

func (e *PetitionPlannedActivity) GetUrl(clientDomain string) string {
	return fmt.Sprintf("%s/%s/%d", clientDomain, url, e.PetitionID)
}

func (e *PetitionPlannedActivityEvent) BeginTo5() int {
	return period.To5(e.Begin)
}

func (e *PetitionPlannedActivityEvent) EndTo5() int {
	return period.To5(e.End) - 1
}
