package petition_repo_models

import (
	"github.com/uptrace/bun"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_planned_activity_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
)

type PetitionPlannedActivityEmployee struct {
	bun.BaseModel                `bun:"table:petition_planned_activity_employees"`
	PlannedActivityEventID       int
	PetitionPlannedActivityEvent *petition_planned_activity_entity.PetitionPlannedActivityEvent `bun:"rel:belongs-to,join:planned_activity_event_id=id"`
	EmployeeID                   int
	Employee                     employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
}

func NewPetitionPlannedActivityEmployeeList(plannedEventList []*petition_planned_activity_entity.PetitionPlannedActivityEvent) []*PetitionPlannedActivityEmployee {
	ssList := make([]*PetitionPlannedActivityEmployee, 0)

	for ix := range plannedEventList {
		for jx := range plannedEventList[ix].Employees {
			ssList = append(ssList, &PetitionPlannedActivityEmployee{
				PlannedActivityEventID: plannedEventList[ix].ID,
				EmployeeID:             plannedEventList[ix].Employees[jx].ID,
			})
		}
	}

	return ssList
}
