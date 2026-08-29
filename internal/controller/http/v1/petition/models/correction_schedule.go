package petition_router_models

import (
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_correction_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

type GetInfoCorrectScheduleRequest struct {
	Dates      []time.Time `form:"dates" time_format:"02.01.2006" time_utc:"1"`
	EmployeeID int         `form:"employee_id"`
}

func (r *GetInfoCorrectScheduleRequest) ToDomain() *petition_correction_schedule_dto.GetInfoCorrectScheduleRequest {
	return &petition_correction_schedule_dto.GetInfoCorrectScheduleRequest{
		Dates:      r.Dates,
		EmployeeID: r.EmployeeID,
	}
}

type CreateChangeScheduleRequest struct {
	EmployeeID int                                    `json:"employee_id" binding:"required"`
	Comment    string                                 `json:"comment"`
	Days       []*CreateChangeScheduleRequest_DayItem `json:"days" binding:"required"`
}

type CreateChangeScheduleRequest_DayItem struct {
	ID      int                                      `json:"id"`
	Date    types.Date                               `json:"date"`
	DayType int                                      `json:"day_type"`
	Shifts  []*CreateChangeScheduleRequest_ShiftItem `json:"shifts"`
}

type CreateChangeScheduleRequest_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (r *CreateChangeScheduleRequest) ToDomain(user *domain.UserIdentity) *petition_correction_schedule_dto.CreateChangeScheduleRequest {
	days := make([]*petition_models.DayItem, len(r.Days))

	for ix := range r.Days {
		days[ix] = r.Days[ix].toDomain()
	}

	return &petition_correction_schedule_dto.CreateChangeScheduleRequest{
		EmployeeID: r.EmployeeID,
		Comment:    r.Comment,
		Days:       days,
		User:       user,
	}
}

func (r *CreateChangeScheduleRequest_DayItem) toDomain() *petition_models.DayItem {
	shifts := make([]*petition_models.ShiftItem, len(r.Shifts))

	for ix := range r.Shifts {
		shifts[ix] = r.Shifts[ix].toDomain()
	}

	return &petition_models.DayItem{
		ID:      r.ID,
		Date:    r.Date,
		DayType: r.DayType,
		Shifts:  shifts,
	}
}

func (r *CreateChangeScheduleRequest_ShiftItem) toDomain() *petition_models.ShiftItem {
	return &petition_models.ShiftItem{
		TimeStart: r.TimeStart,
		TimeEnd:   r.TimeEnd,
		Duration:  r.Duration,
	}
}

func (r *CreateChangeScheduleRequest) Restrict(user *domain.UserIdentity) *CreateChangeScheduleRequest {
	if user.RoleID == employee_entity.RoleOp {
		r.EmployeeID = user.ID
	}
	return r
}

type CreateSideScheduleRequest struct {
	EmployeeID int                                  `json:"employee_id" binding:"required"`
	Comment    string                               `json:"comment"`
	Days       []*CreateSideScheduleRequest_DayItem `json:"days" binding:"required"`
}

type CreateSideScheduleRequest_DayItem struct {
	ID      int                                      `json:"id"`
	Date    types.Date                               `json:"date"`
	DayType int                                      `json:"day_type"`
	Shifts  []*CreateChangeScheduleRequest_ShiftItem `json:"shifts"`
}

type CreateSideScheduleRequest_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (r *CreateSideScheduleRequest) ToDomain(user *domain.UserIdentity) *petition_correction_schedule_dto.CreateSideScheduleRequest {
	days := make([]*petition_models.DayItem, len(r.Days))

	for ix := range r.Days {
		days[ix] = r.Days[ix].toDomain()
	}

	return &petition_correction_schedule_dto.CreateSideScheduleRequest{
		EmployeeID: r.EmployeeID,
		Comment:    r.Comment,
		Days:       days,
		User:       user,
	}
}

func (r *CreateSideScheduleRequest_DayItem) toDomain() *petition_models.DayItem {
	shifts := make([]*petition_models.ShiftItem, len(r.Shifts))

	for ix := range r.Shifts {
		shifts[ix] = r.Shifts[ix].toDomain()
	}

	return &petition_models.DayItem{
		ID:      r.ID,
		Date:    r.Date,
		DayType: r.DayType,
		Shifts:  shifts,
	}
}

func (r *CreateSideScheduleRequest) Restrict(user *domain.UserIdentity) *CreateSideScheduleRequest {
	if user.RoleID == employee_entity.RoleOp {
		r.EmployeeID = user.ID
	}
	return r
}

type GetCorrectionScheduleListRequest struct {
	PetitionBeginAt time.Time `form:"petition_begin_at" time_format:"02.01.2006"`
	PetitionEndAt   time.Time `form:"petition_end_at" time_format:"02.01.2006"`
	ScheduleBeginAt time.Time `form:"schedule_begin_at" time_format:"02.01.2006"`
	ScheduleEndAt   time.Time `form:"schedule_end_at" time_format:"02.01.2006"`

	PetitionID         int                        `form:"petition_id"`
	StatusIDList       []petition_entity.StatusID `form:"status_id"`
	TypeIDList         []petition_entity.TypeID   `form:"type_id"`
	ProjectIDList      []int                      `form:"project_id"`
	ProjectGroupIDList []int                      `form:"project_group_id"`
	OperatorIDList     []int                      `form:"operator_id"`
	LocationIDList     []int                      `form:"location_id"`
	PerformerIDList    []int                      `form:"performer_id"`

	Sorting *struct {
		Field string `form:"sort_field"`
		Type  string `form:"sort_type"`
	}
}

func (r *GetCorrectionScheduleListRequest) ToDomain(user *domain.UserIdentity) *petition_correction_schedule_dto.GetCorrectionScheduleListRequest {
	reqData := &petition_correction_schedule_dto.GetCorrectionScheduleListRequest{
		PetitionBeginAt:    r.PetitionBeginAt,
		PetitionEndAt:      r.PetitionEndAt,
		ScheduleBeginAt:    r.ScheduleBeginAt,
		ScheduleEndAt:      r.ScheduleEndAt,
		PetitionID:         r.PetitionID,
		StatusIDList:       r.StatusIDList,
		TypeIDList:         r.TypeIDList,
		ProjectIDList:      r.ProjectIDList,
		ProjectGroupIDList: r.ProjectGroupIDList,
		PerformerIDList:    r.PerformerIDList,
		OperatorIDList:     r.OperatorIDList,
		LocationIDList:     r.LocationIDList,
		User:               user,
	}

	if r.Sorting != nil {
		reqData.Sorting = domain.NewSorting(r.Sorting.Field, r.Sorting.Type)
	}

	return reqData
}

type GetCorrectionScheduleRequest struct {
	ID int `uri:"petition_id"`
}

func (r *GetCorrectionScheduleRequest) ToDomain(user *domain.UserIdentity) *petition_correction_schedule_dto.GetCorrectionScheduleRequest {
	return &petition_correction_schedule_dto.GetCorrectionScheduleRequest{
		ID:   r.ID,
		User: user,
	}
}
