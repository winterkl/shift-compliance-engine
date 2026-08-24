package petition_repo_models

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

type PetitionApprover struct {
	PetitionID int                       `bun:",pk"`
	Petition   *petition_entity.Petition `bun:"rel:belongs-to,join:petition_id=id"`
	EmployeeID int                       `bun:",pk"`
	Employee   *employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
}

func NewPetitionApprover(petitionID int, employee *employee_entity.Employee) *PetitionApprover {
	return &PetitionApprover{
		PetitionID: petitionID,
		EmployeeID: employee.ID,
	}
}

func NewPetitionApproverList(petitionID int, employeeList []*employee_entity.Employee) []*PetitionApprover {
	approvers := make([]*PetitionApprover, len(employeeList))
	for ix := range employeeList {
		approvers[ix] = NewPetitionApprover(petitionID, employeeList[ix])
	}
	return approvers
}
