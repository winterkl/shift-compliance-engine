package petition_repo_models

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

type PetitionWatcher struct {
	PetitionID int                       `bun:",pk"`
	Petition   *petition_entity.Petition `bun:"rel:belongs-to,join:petition_id=id"`
	EmployeeID int                       `bun:",pk"`
	Employee   *employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
}

func NewPetitionWatcher(petitionID int, employee *employee_entity.Employee) *PetitionWatcher {
	return &PetitionWatcher{
		PetitionID: petitionID,
		EmployeeID: employee.ID,
	}
}

func NewPetitionWatcherList(petitionID int, employeeList []*employee_entity.Employee) []*PetitionWatcher {
	watchers := make([]*PetitionWatcher, len(employeeList))
	for ix := range employeeList {
		watchers[ix] = NewPetitionWatcher(petitionID, employeeList[ix])
	}
	return watchers
}
