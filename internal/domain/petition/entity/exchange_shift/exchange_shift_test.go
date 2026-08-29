package petition_exchange_shift_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

func ptrBool(b bool) *bool {
	return &b
}

func TestPetitionExchangeShift_TakePetitionAndGetUrl(t *testing.T) {
	petition := &petition_entity.Petition{ID: 10}
	entity := &PetitionExchangeShift{
		PetitionID: 10,
		Petition:   petition,
	}

	assert.Same(t, petition, entity.TakePetition())
	assert.Equal(t, "https://example.com/graph/exchange-petition/10", entity.GetUrl("https://example.com"))
}

func TestPetitionExchangeShift_GetEmployeeLocalRoleList(t *testing.T) {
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
			petition:   &petition_entity.Petition{AuthorID: 10},
			userID:     10,
			want:       petition_entity.LocalRoleList{petition_entity.RoleAuthor, petition_entity.RoleOperator},
		},
		{
			name:       "User has no roles, returns RoleOther",
			operatorID: 20,
			petition:   &petition_entity.Petition{},
			userID:     99,
			want:       petition_entity.LocalRoleList{petition_entity.RoleOther},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionExchangeShift{
				OperatorID: tt.operatorID,
				Petition:   tt.petition,
			}
			got := entity.getEmployeeLocalRoleList(tt.userID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionExchangeShift_GetAuthorExchangeShiftAndDay(t *testing.T) {
	day := &schedule_entity.ScheduleShiftDay{ID: 1}
	shift := &schedule_entity.ScheduleShift{
		ID:   10,
		Days: []*schedule_entity.ScheduleShiftDay{day},
	}

	entity := &PetitionExchangeShift{
		Petition: &petition_entity.Petition{
			ScheduleShifts: []*schedule_entity.ScheduleShift{shift},
		},
	}

	assert.Same(t, shift, entity.GetAuthorExchangeShift())
	assert.Same(t, day, entity.GetAuthorExchangeDay())

	// Пустые дни у автора
	emptyShift := &schedule_entity.ScheduleShift{ID: 20, Days: nil}
	entityEmpty := &PetitionExchangeShift{
		Petition: &petition_entity.Petition{
			ScheduleShifts: []*schedule_entity.ScheduleShift{emptyShift},
		},
	}
	assert.Nil(t, entityEmpty.GetAuthorExchangeDay())
}

func TestPetitionExchangeShift_GetExchangeScheduleShiftDay(t *testing.T) {
	authorDay := &schedule_entity.ScheduleShiftDay{ID: 100}
	participantDay := &schedule_entity.ScheduleShiftDay{ID: 200}

	entity := &PetitionExchangeShift{
		Petition: &petition_entity.Petition{
			ScheduleShifts: []*schedule_entity.ScheduleShift{
				{Days: []*schedule_entity.ScheduleShiftDay{authorDay}},
			},
		},
		ExchangeParticipants: []*PetitionExchangeParticipants{
			{
				ScheduleShift: &schedule_entity.ScheduleShift{
					EmployeeID: 42,
					Days:       []*schedule_entity.ScheduleShiftDay{participantDay},
				},
			},
		},
	}

	// 1. Поиск по EmployeeID участника
	gotParticipantDay := entity.GetExchangeScheduleShiftDay(42)
	assert.Same(t, participantDay, gotParticipantDay)

	// 2. Сотрудник не найден — фоллбэк на день автора
	gotFallbackDay := entity.GetExchangeScheduleShiftDay(999)
	assert.Same(t, authorDay, gotFallbackDay)
}

func TestPetitionExchangeShift_ParticipantsManagement(t *testing.T) {
	p1 := &PetitionExchangeParticipants{ID: 1, StatusID: WaitExchangeStatus}
	p2 := &PetitionExchangeParticipants{ID: 2, StatusID: AcceptedExchangeStatus}
	p3 := &PetitionExchangeParticipants{ID: 3, StatusID: RefusedExchangeStatus}

	entity := &PetitionExchangeShift{
		ID:                   10,
		ExchangeParticipants: []*PetitionExchangeParticipants{p1, p2, p3},
	}

	t.Run("GetParticipateByID", func(t *testing.T) {
		assert.Same(t, p2, entity.GetParticipateByID(2))
		assert.Nil(t, entity.GetParticipateByID(999))
	})

	t.Run("SetParticipateStatus", func(t *testing.T) {
		entity.SetParticipateStatus(1, AcceptedExchangeStatus)
		assert.Equal(t, AcceptedExchangeStatus, p1.StatusID)
		// Возвращаем обратно для следующего теста
		p1.StatusID = WaitExchangeStatus
	})

	t.Run("CancelParticipants only cancels WaitExchangeStatus", func(t *testing.T) {
		entity.CancelParticipants()
		assert.Equal(t, CancelExchangeStatus, p1.StatusID)
		assert.Equal(t, AcceptedExchangeStatus, p2.StatusID)
		assert.Equal(t, RefusedExchangeStatus, p3.StatusID)
	})

	t.Run("AddParticipant appends new participant", func(t *testing.T) {
		newPart := entity.AddParticipant(999)
		assert.NotNil(t, newPart)
		assert.Equal(t, entity.ID, newPart.ExchangeShiftID)
		assert.Equal(t, 999, newPart.ScheduleShiftID)
		assert.Equal(t, WaitExchangeStatus, newPart.StatusID)
		assert.Len(t, entity.ExchangeParticipants, 4)
	})

	t.Run("GetExchangeParticipantAcceptedShift", func(t *testing.T) {
		acceptedShift := &schedule_entity.ScheduleShift{ID: 555}
		entityAccepted := &PetitionExchangeShift{
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{StatusID: WaitExchangeStatus},
				{StatusID: AcceptedExchangeStatus, ScheduleShift: acceptedShift},
			},
		}
		assert.Same(t, acceptedShift, entityAccepted.GetExchangeParticipantAcceptedShift())

		// Если принятого нет
		entityNoAccepted := &PetitionExchangeShift{
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{StatusID: WaitExchangeStatus},
			},
		}
		assert.Nil(t, entityNoAccepted.GetExchangeParticipantAcceptedShift())
	})
}

func TestPetitionExchangeShift_GetRgIDs(t *testing.T) {
	authorProject := &project_entity.Project{
		ID: 1,
		EmployeeRoles: []project_entity.ProjectEmployeeRole{
			{Role: employee_entity.RoleRg, EmployeeID: 101},
			{Role: employee_entity.RoleSv, EmployeeID: 102},
		},
	}
	sameProject := &project_entity.Project{
		ID: 1,
		EmployeeRoles: []project_entity.ProjectEmployeeRole{
			{Role: employee_entity.RoleRg, EmployeeID: 101},
		},
	}
	otherProject := &project_entity.Project{
		ID: 2,
		EmployeeRoles: []project_entity.ProjectEmployeeRole{
			{Role: employee_entity.RoleRg, EmployeeID: 201},
		},
	}

	tests := []struct {
		name          string
		authorShift   *schedule_entity.ScheduleShift
		operatorShift *schedule_entity.ScheduleShift
		want          []int
	}{
		{
			name: "Same project: collects RG only once from author's project",
			authorShift: &schedule_entity.ScheduleShift{
				Project: authorProject,
			},
			operatorShift: &schedule_entity.ScheduleShift{
				Project: sameProject,
			},
			want: []int{101},
		},
		{
			name: "Different projects: collects RG from both projects",
			authorShift: &schedule_entity.ScheduleShift{
				Project: authorProject,
			},
			operatorShift: &schedule_entity.ScheduleShift{
				Project: otherProject,
			},
			want: []int{101, 201},
		},
		{
			name: "No accepted operator shift: returns only author RG",
			authorShift: &schedule_entity.ScheduleShift{
				Project: authorProject,
			},
			operatorShift: nil,
			want:          []int{101},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					ScheduleShifts: []*schedule_entity.ScheduleShift{tt.authorShift},
				},
			}
			if tt.operatorShift != nil {
				entity.ExchangeParticipants = []*PetitionExchangeParticipants{
					{
						StatusID:      AcceptedExchangeStatus,
						ScheduleShift: tt.operatorShift,
					},
				}
			}

			got := entity.GetRgIDs()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPetitionExchangeShift_IsDurationMatch(t *testing.T) {
	testDate := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)

	createDayWithWorkShift := func(begin, end int) *schedule_entity.ScheduleShiftDay {
		day := &schedule_entity.ScheduleShiftDay{Day: testDate}
		ws := &schedule_entity.ScheduleWorkShift{
			Day:   day,
			Begin: begin,
			End:   end,
		}
		day.WorkShifts = []*schedule_entity.ScheduleWorkShift{ws}
		return day
	}

	t.Run("Durations match", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{Days: []*schedule_entity.ScheduleShiftDay{createDayWithWorkShift(0, 100)}},
				},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{
					StatusID: AcceptedExchangeStatus,
					ScheduleShift: &schedule_entity.ScheduleShift{
						Days: []*schedule_entity.ScheduleShiftDay{createDayWithWorkShift(0, 100)},
					},
				},
			},
		}
		assert.Equal(t, ptrBool(true), entity.IsDurationMatch())
	})

	t.Run("Durations do not match", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{Days: []*schedule_entity.ScheduleShiftDay{createDayWithWorkShift(0, 100)}},
				},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{
					StatusID: AcceptedExchangeStatus,
					ScheduleShift: &schedule_entity.ScheduleShift{
						Days: []*schedule_entity.ScheduleShiftDay{createDayWithWorkShift(0, 50)},
					},
				},
			},
		}
		assert.Equal(t, ptrBool(false), entity.IsDurationMatch())
	})

	t.Run("Returns nil when accepted day is missing", func(t *testing.T) {
		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{
					{Days: []*schedule_entity.ScheduleShiftDay{createDayWithWorkShift(0, 100)}},
				},
			},
		}
		assert.Nil(t, entity.IsDurationMatch())
	})
}

func TestPetitionExchangeShift_IsPeriodMatch(t *testing.T) {
	t.Run("Non-work days: DayType matches", func(t *testing.T) {
		authorDay := &schedule_entity.ScheduleShiftDay{DayTypeID: schedule_entity.DayTypeDayOffID}
		operatorDay := &schedule_entity.ScheduleShiftDay{DayTypeID: schedule_entity.DayTypeDayOffID}

		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{{Days: []*schedule_entity.ScheduleShiftDay{authorDay}}},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{StatusID: AcceptedExchangeStatus, ScheduleShift: &schedule_entity.ScheduleShift{Days: []*schedule_entity.ScheduleShiftDay{operatorDay}}},
			},
		}
		assert.Equal(t, ptrBool(true), entity.IsPeriodMatch())
	})

	t.Run("Work days: WorkShifts match", func(t *testing.T) {
		authorDay := &schedule_entity.ScheduleShiftDay{
			DayTypeID: schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{
				{Begin: 10, End: 50},
			},
		}
		operatorDay := &schedule_entity.ScheduleShiftDay{
			DayTypeID: schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{
				{Begin: 10, End: 50},
			},
		}

		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{{Days: []*schedule_entity.ScheduleShiftDay{authorDay}}},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{StatusID: AcceptedExchangeStatus, ScheduleShift: &schedule_entity.ScheduleShift{Days: []*schedule_entity.ScheduleShiftDay{operatorDay}}},
			},
		}
		assert.Equal(t, ptrBool(true), entity.IsPeriodMatch())
	})

	t.Run("Work days: WorkShifts do not match", func(t *testing.T) {
		authorDay := &schedule_entity.ScheduleShiftDay{
			DayTypeID: schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{
				{Begin: 10, End: 50},
			},
		}
		operatorDay := &schedule_entity.ScheduleShiftDay{
			DayTypeID: schedule_entity.DayTypeWorkID,
			WorkShifts: []*schedule_entity.ScheduleWorkShift{
				{Begin: 20, End: 60},
			},
		}

		entity := &PetitionExchangeShift{
			Petition: &petition_entity.Petition{
				ScheduleShifts: []*schedule_entity.ScheduleShift{{Days: []*schedule_entity.ScheduleShiftDay{authorDay}}},
			},
			ExchangeParticipants: []*PetitionExchangeParticipants{
				{StatusID: AcceptedExchangeStatus, ScheduleShift: &schedule_entity.ScheduleShift{Days: []*schedule_entity.ScheduleShiftDay{operatorDay}}},
			},
		}
		assert.Nil(t, entity.IsPeriodMatch())
	})
}

func TestPetitionExchangeShift_GetAcceptParticipatePetitionStatus(t *testing.T) {
	testDate := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	createDay := func(begin, end int) *schedule_entity.ScheduleShiftDay {
		day := &schedule_entity.ScheduleShiftDay{
			Day:       testDate,
			DayTypeID: schedule_entity.DayTypeWorkID,
		}
		day.WorkShifts = []*schedule_entity.ScheduleWorkShift{
			{Day: day, Begin: begin, End: end},
		}
		return day
	}

	tests := []struct {
		name          string
		authorShift   *schedule_entity.ScheduleShift
		operatorShift *schedule_entity.ScheduleShift
		wantStatus    int
	}{
		{
			name: "Different project IDs returns StatusWaitingBossApprove",
			authorShift: &schedule_entity.ScheduleShift{
				ProjectID: 1,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
			},
			operatorShift: &schedule_entity.ScheduleShift{
				ProjectID: 2,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
			},
			wantStatus: petition_entity.StatusWaitingBossApprove,
		},
		{
			name: "Both duration and period match: returns AutoExchangeParam (StatusApproved)",
			authorShift: &schedule_entity.ScheduleShift{
				ProjectID: 1,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
				Project: &project_entity.Project{
					ProjectSettingsExchange: []*project_entity.ProjectSettingsExchange{
						{
							Setting:  project_entity.ShiftDuration,
							Match:    project_entity.AutoExchangeParam,
							Mismatch: project_entity.ManagerInvolvementParam,
						},
						{
							Setting:  project_entity.WorkingPeriod,
							Match:    project_entity.AutoExchangeParam,
							Mismatch: project_entity.ManagerInvolvementParam,
						},
					},
				},
			},
			operatorShift: &schedule_entity.ScheduleShift{
				ProjectID: 1,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
			},
			wantStatus: petition_entity.StatusApproved,
		},
		{
			name: "Mismatch in parameters returns StatusWaitingBossApprove",
			authorShift: &schedule_entity.ScheduleShift{
				ProjectID: 1,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
				Project: &project_entity.Project{
					ProjectSettingsExchange: []*project_entity.ProjectSettingsExchange{
						{
							Setting:  project_entity.ShiftDuration,
							Match:    project_entity.AutoExchangeParam,
							Mismatch: project_entity.ManagerInvolvementParam,
						},
						{
							Setting:  project_entity.WorkingPeriod,
							Match:    project_entity.ManagerInvolvementParam, // Не совпадает с duration
							Mismatch: project_entity.ManagerInvolvementParam,
						},
					},
				},
			},
			operatorShift: &schedule_entity.ScheduleShift{
				ProjectID: 1,
				Days:      []*schedule_entity.ScheduleShiftDay{createDay(0, 100)},
			},
			wantStatus: petition_entity.StatusWaitingBossApprove,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entity := &PetitionExchangeShift{
				Petition: &petition_entity.Petition{
					ScheduleShifts: []*schedule_entity.ScheduleShift{tt.authorShift},
				},
				ExchangeParticipants: []*PetitionExchangeParticipants{
					{
						StatusID:      AcceptedExchangeStatus,
						ScheduleShift: tt.operatorShift,
					},
				},
			}

			got := entity.GetAcceptParticipatePetitionStatus()
			assert.Equal(t, tt.wantStatus, got)
		})
	}
}
