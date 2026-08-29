package petition_entity

import (
	"time"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
)

type PropertyID = int

const (
	PropertyStatus       PropertyID = 1
	PropertyPerformer    PropertyID = 2
	PropertyApprovers    PropertyID = 3
	PropertyWatchers     PropertyID = 4
	PropertyParticipants PropertyID = 5
)

var mpPropertyList = domain.MpIdentifierTitle{
	PropertyStatus:       "Статус заявки",
	PropertyPerformer:    "Планировщик",
	PropertyApprovers:    "Согласующие",
	PropertyWatchers:     "Наблюдатели",
	PropertyParticipants: "Статус отклика",
}

type PetitionChange struct {
	bun.BaseModel `bun:"table:petition_changes"`
	ID            int `bun:"id,pk,autoincrement"`
	PetitionID    int
	Petition      *Petition `bun:"rel:belongs-to,join:petition_id=id"`
	EmployeeID    int
	Employee      *employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
	CreatedAt     time.Time                 `bun:",nullzero"`
	PropertyID    PropertyID
	ValueFrom     string
	ValueTo       string
}

func (change *PetitionChange) GetPropertyTitle() string {
	return mpPropertyList[change.PropertyID]
}
