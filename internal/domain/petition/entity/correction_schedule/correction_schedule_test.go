package petition_correction_schedule_entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

func TestPetitionCorrectionSchedule_HasFiredDay(t *testing.T) {
	nonFiredDayTypeID := schedule.FiredDayTypeID + 1

	tests := []struct {
		name   string
		shifts []*schedule.ScheduleShift
		want   bool
	}{
		{
			name: "Returns true when non-snapshot shift has a fired day",
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_CHANGE,
					Days: []*schedule.ScheduleShiftDay{
						{DayTypeID: nonFiredDayTypeID},
						{DayTypeID: schedule.FiredDayTypeID},
					},
				},
			},
			want: true,
		},
		{
			name: "Returns false when fired day is in TYPE_PLANNED_SHAPSHOT shift",
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_PLANNED_SHAPSHOT, // Плановые снапшоты игнорируются
					Days: []*schedule.ScheduleShiftDay{
						{DayTypeID: schedule.FiredDayTypeID},
					},
				},
			},
			want: false,
		},
		{
			name: "Returns false when all days are regular (non-fired)",
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_REAL,
					Days: []*schedule.ScheduleShiftDay{
						{DayTypeID: nonFiredDayTypeID},
					},
				},
			},
			want: false,
		},
		{
			name:   "Returns false when shifts slice is empty",
			shifts: []*schedule.ScheduleShift{},
			want:   false,
		},
		{
			name: "Returns false when shifts have empty days slice",
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_CHANGE,
					Days: []*schedule.ScheduleShiftDay{},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					ScheduleShifts: tt.shifts,
				},
			}

			got := entity.HasFiredDay()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionCorrectionSchedule_IsExpiredByTime(t *testing.T) {
	baseTime := time.Date(2024, time.May, 10, 14, 30, 0, 0, time.UTC)

	tests := []struct {
		name      string
		timePoint time.Time
		shifts    []*schedule.ScheduleShift
		want      bool
	}{
		{
			name:      "Not expired: shift has a day in the future",
			timePoint: baseTime, // 2024-05-10
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_CHANGE,
					Days: []*schedule.ScheduleShiftDay{
						{Day: time.Date(2024, time.May, 11, 0, 0, 0, 0, time.UTC)}, // после 2024-05-10
					},
				},
			},
			want: false,
		},
		{
			name:      "Expired: all days are in the past",
			timePoint: baseTime,
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_CHANGE,
					Days: []*schedule.ScheduleShiftDay{
						{Day: time.Date(2024, time.May, 9, 0, 0, 0, 0, time.UTC)},
					},
				},
			},
			want: true,
		},
		{
			name:      "Expired: day is equal to truncated timePoint (not strictly after)",
			timePoint: baseTime,
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_CHANGE,
					Days: []*schedule.ScheduleShiftDay{
						{Day: time.Date(2024, time.May, 10, 0, 0, 0, 0, time.UTC)}, // Равен timePoint.Truncate(24h)
					},
				},
			},
			want: true,
		},
		{
			name:      "Expired: future day is in snapshot shift, which should be ignored",
			timePoint: baseTime,
			shifts: []*schedule.ScheduleShift{
				{
					Type: schedule.TYPE_PLANNED_SHAPSHOT,
					Days: []*schedule.ScheduleShiftDay{
						{Day: time.Date(2024, time.May, 15, 0, 0, 0, 0, time.UTC)}, // будущий день, но в снапшоте
					},
				},
			},
			want: true,
		},
		{
			name:      "Expired: shifts list is empty",
			timePoint: baseTime,
			shifts:    nil,
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionCorrectionSchedule{
				Petition: &petition_entity.Petition{
					ScheduleShifts: tt.shifts,
				},
			}

			got := entity.IsExpiredByTime(tt.timePoint)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionCorrectionSchedule_TakePetition(t *testing.T) {
	expectedPetition := &petition_entity.Petition{ID: 100}
	entity := &PetitionCorrectionSchedule{
		Petition: expectedPetition,
	}

	got := entity.TakePetition()
	assert.Same(t, expectedPetition, got)
}

func TestPetitionCorrectionSchedule_GetEmployeeLocalRoleList(t *testing.T) {
	tests := []struct {
		name       string
		operatorID int
		petition   *petition_entity.Petition
		userID     int
		want       petition_entity.LocalRoleList
	}{
		{
			name:       "User is operator only",
			operatorID: 10,
			petition:   &petition_entity.Petition{},
			userID:     10,
			want:       petition_entity.LocalRoleList{petition_entity.RoleOperator},
		},
		{
			name:       "User is both author and operator",
			operatorID: 10,
			petition: &petition_entity.Petition{
				AuthorID: 10,
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RoleAuthor, petition_entity.RoleOperator},
		},
		{
			name:       "User has role in petition (performer) but is not operator",
			operatorID: 20,
			petition: &petition_entity.Petition{
				PerformerID: 10,
			},
			userID: 10,
			want:   petition_entity.LocalRoleList{petition_entity.RolePerformer},
		},
		{
			name:       "User has no roles anywhere, returns RoleOther",
			operatorID: 20,
			petition: &petition_entity.Petition{
				AuthorID: 30,
			},
			userID: 999,
			want:   petition_entity.LocalRoleList{petition_entity.RoleOther},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionCorrectionSchedule{
				OperatorID: tt.operatorID,
				Petition:   tt.petition,
			}

			got := entity.getEmployeeLocalRoleList(tt.userID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionCorrectionSchedule_GetUrl(t *testing.T) {
	entity := &PetitionCorrectionSchedule{
		PetitionID: 789,
	}

	clientDomain := "https://wfm.example.com"
	want := "https://wfm.example.com/graph/petition/789"

	got := entity.GetUrl(clientDomain)
	assert.Equal(t, want, got)
}
