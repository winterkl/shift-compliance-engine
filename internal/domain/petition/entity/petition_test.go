package petition_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestPetition_IsClosed(t *testing.T) {
	tests := []struct {
		name     string
		statusID StatusID
		want     bool
	}{
		{
			name:     "StatusCanceled is closed",
			statusID: StatusCanceled,
			want:     true,
		},
		{
			name:     "StatusCreated is not closed",
			statusID: StatusCreated,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			petition := &Petition{
				StatusID: tt.statusID,
			}
			assert.Equal(t, tt.want, petition.IsClosed())
		})
	}
}

func TestPetition_AddChange(t *testing.T) {
	petition := &Petition{ID: 10}
	employeeID := 42
	propertyID := PropertyStatus
	from := "В работе"
	to := "Согласовано"

	petition.AddChange(employeeID, propertyID, from, to)

	assert.Len(t, petition.Changes, 1)
	change := petition.Changes[0]
	assert.Equal(t, petition.ID, change.PetitionID)
	assert.Equal(t, employeeID, change.EmployeeID)
	assert.Equal(t, propertyID, change.PropertyID)
	assert.Equal(t, from, change.ValueFrom)
	assert.Equal(t, to, change.ValueTo)

	// Проверяем, что дата заполнена и совпадает с NowTimeUTC() с точностью до пары секунд
	assert.False(t, change.CreatedAt.IsZero())
	assert.WithinDuration(t, time_utils.NowTimeUTC(), change.CreatedAt, 2*time.Second)
}

func TestPetition_AddWatcher(t *testing.T) {
	petition := &Petition{}
	employeeID := 77

	petition.AddWatcher(employeeID)

	assert.Len(t, petition.Watchers, 1)
	assert.Equal(t, employeeID, petition.Watchers[0].ID)
}

func TestPetition_AddApprover(t *testing.T) {
	petition := &Petition{}
	employeeID := 88

	petition.AddApprover(employeeID)

	assert.Len(t, petition.Approvers, 1)
	assert.Equal(t, employeeID, petition.Approvers[0].ID)
}

func TestPetition_AddComment(t *testing.T) {
	petition := &Petition{ID: 15}
	employeeID := 99
	content := "Тестовый комментарий"

	petition.AddComment(employeeID, content)

	assert.Len(t, petition.Comments, 1)
	comment := petition.Comments[0]
	assert.Equal(t, petition.ID, comment.PetitionID)
	assert.Equal(t, employeeID, comment.AuthorID)
	assert.Equal(t, content, comment.Content)
}

func TestPetition_GetEmployeeLocalRoleList(t *testing.T) {
	tests := []struct {
		name     string
		petition *Petition
		userID   int
		want     LocalRoleList
	}{
		{
			name: "User is author only",
			petition: &Petition{
				AuthorID: 1,
			},
			userID: 1,
			want:   LocalRoleList{RoleAuthor},
		},
		{
			name: "User is performer only",
			petition: &Petition{
				PerformerID: 2,
			},
			userID: 2,
			want:   LocalRoleList{RolePerformer},
		},
		{
			name: "User is approver only",
			petition: &Petition{
				Approvers: []*employee_entity.Employee{
					{ID: 3},
					{ID: 4},
				},
			},
			userID: 3,
			want:   LocalRoleList{RoleApprover},
		},
		{
			name: "User is watcher only",
			petition: &Petition{
				Watchers: []*employee_entity.Employee{
					{ID: 5},
				},
			},
			userID: 5,
			want:   LocalRoleList{RoleWatcher},
		},
		{
			name: "User has multiple roles (Author and Approver)",
			petition: &Petition{
				AuthorID: 10,
				Approvers: []*employee_entity.Employee{
					{ID: 10},
				},
			},
			userID: 10,
			want:   LocalRoleList{RoleAuthor, RoleApprover},
		},
		{
			name: "User has no roles in petition",
			petition: &Petition{
				AuthorID:    1,
				PerformerID: 2,
			},
			userID: 999,
			want:   LocalRoleList{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.petition.GetEmployeeLocalRoleList(tt.userID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetition_GetEditableShift(t *testing.T) {
	changeShift := &schedule_entity.ScheduleShift{
		ID:   1,
		Type: schedule_entity.TYPE_CHANGE,
	}
	sideShift := &schedule_entity.ScheduleShift{
		ID:   2,
		Type: schedule_entity.TYPE_SIDE,
	}
	plannedShift := &schedule_entity.ScheduleShift{
		ID:   3,
		Type: schedule_entity.TYPE_PLANNED,
	}

	tests := []struct {
		name      string
		shifts    []*schedule_entity.ScheduleShift
		wantShift *schedule_entity.ScheduleShift
	}{
		{
			name:      "Returns TYPE_CHANGE shift",
			shifts:    []*schedule_entity.ScheduleShift{plannedShift, changeShift},
			wantShift: changeShift,
		},
		{
			name:      "Returns TYPE_SIDE shift",
			shifts:    []*schedule_entity.ScheduleShift{plannedShift, sideShift},
			wantShift: sideShift,
		},
		{
			name:      "Returns last editable shift if multiple exist",
			shifts:    []*schedule_entity.ScheduleShift{changeShift, sideShift},
			wantShift: sideShift,
		},
		{
			name:      "No editable shifts returns empty ScheduleShift struct",
			shifts:    []*schedule_entity.ScheduleShift{plannedShift},
			wantShift: &schedule_entity.ScheduleShift{},
		},
		{
			name:      "Empty shifts slice returns empty ScheduleShift struct",
			shifts:    nil,
			wantShift: &schedule_entity.ScheduleShift{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			petition := &Petition{
				ScheduleShifts: tt.shifts,
			}
			got := petition.GetEditableShift()
			assert.Equal(t, tt.wantShift, got)
		})
	}
}

func TestPetition_GetRgIDList(t *testing.T) {
	rgRole := project_entity.ProjectEmployeeRole{
		Role:     employee_entity.RoleRg,
		Employee: employee_entity.Employee{ID: 101},
	}
	rgRole2 := project_entity.ProjectEmployeeRole{
		Role:     employee_entity.RoleRg,
		Employee: employee_entity.Employee{ID: 102},
	}
	svRole := project_entity.ProjectEmployeeRole{
		Role:     employee_entity.RoleSv,
		Employee: employee_entity.Employee{ID: 201},
	}

	tests := []struct {
		name   string
		shifts []*schedule_entity.ScheduleShift
		want   []int
	}{
		{
			name: "Collects RG employee IDs from PlannedSnapshot shift",
			shifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_PLANNED_SHAPSHOT,
					Project: &project_entity.Project{
						EmployeeRoles: []project_entity.ProjectEmployeeRole{
							rgRole,
							svRole,
							rgRole2,
						},
					},
				},
			},
			want: []int{101, 102},
		},
		{
			name: "Ignores RG from shifts that are not PlannedSnapshot",
			shifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_PLANNED,
					Project: &project_entity.Project{
						EmployeeRoles: []project_entity.ProjectEmployeeRole{rgRole},
					},
				},
				{
					Type: schedule_entity.TYPE_CHANGE,
					Project: &project_entity.Project{
						EmployeeRoles: []project_entity.ProjectEmployeeRole{rgRole},
					},
				},
			},
			want: nil,
		},
		{
			name: "Returns nil if PlannedSnapshot has no RG roles",
			shifts: []*schedule_entity.ScheduleShift{
				{
					Type: schedule_entity.TYPE_PLANNED_SHAPSHOT,
					Project: &project_entity.Project{
						EmployeeRoles: []project_entity.ProjectEmployeeRole{svRole},
					},
				},
			},
			want: nil,
		},
		{
			name:   "Returns nil when ScheduleShifts is empty",
			shifts: nil,
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			petition := &Petition{
				ScheduleShifts: tt.shifts,
			}
			got := petition.GetRgIDList()
			assert.Equal(t, tt.want, got)
		})
	}
}
