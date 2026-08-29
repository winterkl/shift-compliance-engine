package entity

import (
	"time"

	"github.com/uptrace/bun"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
)

const EmptyGroupTitle = "Без группы"

const (
	ProjectRoleRg = 1
	ProjectRoleSv = 2
)

type ProjectGroup struct {
	ID       int `bun:"id,pk,autoincrement"`
	Title    string
	IsActive bool
}

type ProjectEmployeeRole struct {
	bun.BaseModel `bun:"table:project_employee_role"`
	ID            int `bun:"id,pk,autoincrement"`
	EmployeeID    int
	Employee      employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
	ProjectID     int
	Role          int
}

func (pe *ProjectEmployeeRole) IsRg() bool {
	return pe.Role == ProjectRoleRg || pe.Role == employee_entity.RoleRg
}

func (pe *ProjectEmployeeRole) IsSv() bool {
	return pe.Role == ProjectRoleSv
}

type ProjectLimitExchange struct {
	ID        int `bun:"id,pk,autoincrement"`
	ProjectID int
	Month     int
	Value     *int
}

type ProjectLinkExchanges struct {
	ProjectID        int
	Project          Project `bun:"rel:belongs-to,join:project_id=id"`
	RelatedProjectID int
	RelatedProject   Project `bun:"rel:belongs-to,join:related_project_id=id"`
}

func (ple *ProjectLinkExchanges) SwapProject() *ProjectLinkExchanges {
	return &ProjectLinkExchanges{
		ProjectID:        ple.RelatedProjectID,
		RelatedProjectID: ple.ProjectID,
	}
}

func (ple *ProjectLinkExchanges) EditCopyProject(projectID int) {
	ple.ProjectID = projectID
}

type SettingsParamID = int

const (
	AutoExchangeParam       SettingsParamID = 1
	ManagerInvolvementParam SettingsParamID = 2
)

type SettingsID = int

const (
	ShiftDuration SettingsID = 1
	WorkingPeriod SettingsID = 2
)

type IsMatch = bool

const (
	Match    IsMatch = true
	Mismatch IsMatch = false
)

type ProjectSettingsExchange struct {
	ID        int `bun:"id,pk,autoincrement"`
	ProjectID int
	Setting   SettingsID
	Match     SettingsParamID
	Mismatch  SettingsParamID
}

type Project struct {
	ID                      int    `bun:"id,pk,autoincrement"`
	ExtID                   string `bun:",nullzero"`
	Title                   string
	Type                    string
	IsActive                bool
	Group                   *ProjectGroup `bun:"rel:belongs-to,join:group_id=id"`
	GroupID                 *int
	CreatedAt               time.Time                  `bun:"default:now()"`
	EmployeeRoles           []ProjectEmployeeRole      `bun:"rel:has-many,join:id=project_id"`
	ProjectLimitExchanges   []*ProjectLimitExchange    `bun:"rel:has-many,join:id=project_id"`
	ProjectSettingsExchange []*ProjectSettingsExchange `bun:"rel:has-many,join:id=project_id"`
}

func (p *Project) GetGroup() (res struct {
	ID    int
	Title string
}) {
	res.Title = EmptyGroupTitle
	if p != nil && p.Group != nil {
		res.ID = p.Group.ID
		res.Title = p.Group.Title
	}
	return res
}

func (p *Project) GetProjectSettingsExchangeParam(setting SettingsID, isMatch *IsMatch) SettingsParamID {
	if isMatch == nil {
		isMatch = new(Mismatch)
	}
	for ix := range p.ProjectSettingsExchange {
		if p.ProjectSettingsExchange[ix].Setting == setting {
			switch *isMatch {
			case Match:
				return p.ProjectSettingsExchange[ix].Match
			case Mismatch:
				return p.ProjectSettingsExchange[ix].Mismatch
			}
		}
	}
	return ManagerInvolvementParam
}

func (p *Project) GetReservedLimit(month, petitionCount int) (*int, *int) {
	exchangeLimit := p.GetLimitByMonth(month)
	if exchangeLimit != nil {
		limit := exchangeLimit.Value
		if limit != nil {
			reservedLimit := *limit - petitionCount
			return limit, &reservedLimit
		}
	}
	return nil, nil
}

func (p *Project) GetLimitByMonth(month int) *ProjectLimitExchange {
	for ix := range p.ProjectLimitExchanges {
		if p.ProjectLimitExchanges[ix].Month == month {
			return p.ProjectLimitExchanges[ix]
		}
	}
	return nil
}

func (p *Project) GetRgAndSvIDs() []int {
	rgIDs := make([]int, 0, len(p.EmployeeRoles))
	for _, er := range p.EmployeeRoles {
		if er.IsRg() || er.IsSv() {
			rgIDs = append(rgIDs, er.EmployeeID)
		}
	}
	return rgIDs
}
