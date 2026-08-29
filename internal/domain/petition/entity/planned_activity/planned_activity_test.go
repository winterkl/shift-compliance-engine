package petition_planned_activity_entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

func TestPetitionPlannedActivity_SetIDToEntities(t *testing.T) {
	tests := []struct {
		name     string
		parentID int
		events   []*PetitionPlannedActivityEvent
	}{
		{
			name:     "Updates PlannedActivityID for all events",
			parentID: 42,
			events: []*PetitionPlannedActivityEvent{
				{ID: 1, PlannedActivityID: 0},
				{ID: 2, PlannedActivityID: 0},
			},
		},
		{
			name:     "Empty events slice",
			parentID: 99,
			events:   []*PetitionPlannedActivityEvent{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionPlannedActivity{
				ID:                    tt.parentID,
				PlannedActivityEvents: tt.events,
			}

			result := entity.SetIDToEntities()

			assert.Equal(t, tt.events, result)
			for _, event := range entity.PlannedActivityEvents {
				assert.Equal(t, tt.parentID, event.PlannedActivityID)
			}
		})
	}
}

func TestPetitionPlannedActivity_TakePetition(t *testing.T) {
	expectedPetition := &petition_entity.Petition{ID: 10}
	entity := &PetitionPlannedActivity{
		Petition: expectedPetition,
	}

	assert.Same(t, expectedPetition, entity.TakePetition())
}

func TestPetitionPlannedActivity_GetUrl(t *testing.T) {
	entity := &PetitionPlannedActivity{
		PetitionID: 777,
	}

	clientDomain := "https://wfm.example.com"
	want := "https://wfm.example.com/graph/planned-activity/777"

	assert.Equal(t, want, entity.GetUrl(clientDomain))
}

func TestPetitionPlannedActivity_GetEmployeeLocalRoleList(t *testing.T) {
	tests := []struct {
		name   string
		entity *PetitionPlannedActivity
		userID int
		want   petition_entity.LocalRoleList
	}{
		{
			name: "User is present in event employees, gets RoleOperator",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{},
				PlannedActivityEvents: []*PetitionPlannedActivityEvent{
					{
						Employees: []*employee_entity.Employee{
							{ID: 10},
							{ID: 20},
						},
					},
				},
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RoleOperator},
		},
		{
			name: "User is author in petition and operator in event",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					AuthorID: 10,
				},
				PlannedActivityEvents: []*PetitionPlannedActivityEvent{
					{
						Employees: []*employee_entity.Employee{
							{ID: 10},
						},
					},
				},
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RoleAuthor, petition_entity.RoleOperator},
		},
		{
			name: "User is neither in petition nor in events, returns RoleOther",
			entity: &PetitionPlannedActivity{
				Petition: &petition_entity.Petition{
					AuthorID: 99,
				},
				PlannedActivityEvents: []*PetitionPlannedActivityEvent{
					{
						Employees: []*employee_entity.Employee{
							{ID: 55},
						},
					},
				},
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RoleOther},
		},
		{
			name: "Empty events slice returns RoleOther for non-petition user",
			entity: &PetitionPlannedActivity{
				Petition:              &petition_entity.Petition{},
				PlannedActivityEvents: nil,
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RoleOther},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.entity.getEmployeeLocalRoleList(tt.userID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionPlannedActivityEvent_BeginTo5(t *testing.T) {
	tests := []struct {
		name  string
		begin time.Time
		want  int
	}{
		{
			name:  "00:00 -> slot 0",
			begin: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
			want:  0, // 0*12 + ceil(0/5) = 0
		},
		{
			name:  "08:00 -> slot 96",
			begin: time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
			want:  96, // 8*12 + ceil(0/5) = 96
		},
		{
			name:  "08:03 rounds up to slot 97",
			begin: time.Date(2024, time.January, 1, 8, 3, 0, 0, time.UTC),
			want:  97, // 8*12 + ceil(3/5) = 96 + 1 = 97
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &PetitionPlannedActivityEvent{
				Begin: tt.begin,
			}
			assert.Equal(t, tt.want, event.BeginTo5())
		})
	}
}

func TestPetitionPlannedActivityEvent_EndTo5(t *testing.T) {
	tests := []struct {
		name string
		end  time.Time
		want int
	}{
		{
			name: "01:00 -> slot 11",
			end:  time.Date(2024, time.January, 1, 1, 0, 0, 0, time.UTC),
			want: 11, // To5 is 12 -> 12 - 1 = 11
		},
		{
			name: "08:05 -> slot 96",
			end:  time.Date(2024, time.January, 1, 8, 5, 0, 0, time.UTC),
			want: 96, // To5 is 8*12 + 1 = 97 -> 97 - 1 = 96
		},
		{
			name: "09:00 -> slot 107",
			end:  time.Date(2024, time.January, 1, 9, 0, 0, 0, time.UTC),
			want: 107, // To5 is 9*12 + 0 = 108 -> 108 - 1 = 107
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &PetitionPlannedActivityEvent{
				End: tt.end,
			}
			assert.Equal(t, tt.want, event.EndTo5())
		})
	}
}
