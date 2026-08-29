package petition_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"slices"
	"time"

	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type Petition struct {
	ID          int `bun:"id,pk,autoincrement"`
	AuthorID    int
	Author      *employee_entity.Employee `bun:"rel:belongs-to,join:author_id=id"`
	PerformerID int                       `bun:",nullzero"`
	Performer   *employee_entity.Employee `bun:"rel:belongs-to,join:performer_id=id"`
	CreatedAt   time.Time                 `bun:",nullzero"`
	UpdatedAt   time.Time                 `bun:",nullzero"`
	ClosedAt    time.Time                 `bun:",nullzero"`
	StatusID    StatusID
	Status      *PetitionStatus `bun:"rel:belongs-to,join:status_id=id"`
	TypeID      TypeID
	Type        *PetitionType               `bun:"rel:belongs-to,join:type_id=id"`
	Comments    []*PetitionComment          `bun:"rel:has-many,join:id=petition_id"`
	Changes     []*PetitionChange           `bun:"rel:has-many,join:id=petition_id"`
	Approvers   []*employee_entity.Employee `bun:"m2m:petition_approvers,join:Petition=Employee"`
	Watchers    []*employee_entity.Employee `bun:"m2m:petition_watchers,join:Petition=Employee"`
	// ScheduleShifts Можно переработать
	ScheduleShifts []*schedule_entity.ScheduleShift `bun:"m2m:petition_schedule_shifts,join:Petition=ScheduleShift"`
}

// IsClosed :: Является ли заявка закрытой
func (e *Petition) IsClosed() bool {
	if slices.Contains(FinalStatusList, e.StatusID) {
		return true
	}

	return false
}

// AddChange :: Добавить изменение
func (e *Petition) AddChange(employeeID int, propertyID PropertyID, from, to string) {
	e.Changes = append(e.Changes, &PetitionChange{
		PetitionID: e.ID,
		EmployeeID: employeeID,
		PropertyID: propertyID,
		CreatedAt:  time_utils.NowTimeUTC(),
		ValueFrom:  from,
		ValueTo:    to,
	})
}

// AddWatcher :: Добавить наблюдателя
func (e *Petition) AddWatcher(employeeID int) {
	e.Watchers = append(e.Watchers, &employee_entity.Employee{ID: employeeID})
}

// AddApprover :: Добавить согласующего
func (e *Petition) AddApprover(employeeID int) {
	e.Approvers = append(e.Approvers, &employee_entity.Employee{ID: employeeID})
}

// AddComment :: Добавить комментарий
func (e *Petition) AddComment(employeeID int, content string) {
	e.Comments = append(e.Comments, NewPetitionComment(e.ID, employeeID, content))
}

// GetEmployeeLocalRoleList :: Получение локальных ролей сотрудника в заявке
func (e *Petition) GetEmployeeLocalRoleList(userID int) LocalRoleList {
	localRoleList := make(LocalRoleList, 0)

	if e.AuthorID == userID {
		localRoleList = append(localRoleList, RoleAuthor)
	}

	if e.PerformerID == userID {
		localRoleList = append(localRoleList, RolePerformer)
	}

	for ix := range e.Approvers {
		if e.Approvers[ix].ID == userID {
			localRoleList = append(localRoleList, RoleApprover)
		}
	}

	for ix := range e.Watchers {
		if e.Watchers[ix].ID == userID {
			localRoleList = append(localRoleList, RoleWatcher)
		}
	}

	return localRoleList
}

// GetRgIDList :: Получение руководителей в заявке
func (e *Petition) GetRgIDList() []int {
	var rgIDList []int

	for _, ss := range e.ScheduleShifts {
		if ss.IsPlannedSnapshot() {
			for _, er := range ss.Project.EmployeeRoles {
				if er.IsRg() {
					rgIDList = append(rgIDList, er.Employee.ID)
				}
			}
		}
	}
	return rgIDList
}

// GetEditableShift :: Получение изменяемой смены
func (e *Petition) GetEditableShift() *schedule_entity.ScheduleShift {
	editableShift := &schedule_entity.ScheduleShift{}

	for ix := range e.ScheduleShifts {
		if e.ScheduleShifts[ix].IsChange() || e.ScheduleShifts[ix].IsSide() {
			editableShift = e.ScheduleShifts[ix]
		}
	}

	return editableShift
}
