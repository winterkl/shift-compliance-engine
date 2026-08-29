package petition_router_models

import (
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

type GetExchangeShiftInfoRequest struct {
	Date       time.Time `form:"date" time_format:"02.01.2006" time_utc:"1"`
	EmployeeID int       `form:"employee_id"`
}

func (reqData *GetExchangeShiftInfoRequest) Restrict(user *domain.UserIdentity) *GetExchangeShiftInfoRequest {
	if user.RoleID == employee_entity.RoleOp {
		reqData.EmployeeID = user.ID
	}
	return reqData
}

func (reqData *GetExchangeShiftInfoRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.GetExchangeShiftInfoRequest {
	return &petition_exchange_shift_dto.GetExchangeShiftInfoRequest{
		Date:       reqData.Date,
		EmployeeID: reqData.EmployeeID,
		User:       user,
	}
}

type CreateExchangeShiftRequest struct {
	EmployeeID  int                                         `json:"employee_id"`
	Comment     string                                      `json:"comment"`
	ExchangeDay *CreatePetitionExchangeShiftRequest_DayItem `json:"exchange_day"`
}

type CreatePetitionExchangeShiftRequest_DayItem struct {
	ID      int                                             `json:"id"`
	Date    types.Date                                      `json:"date"`
	DayType int                                             `json:"day_type"`
	Shifts  []*CreatePetitionExchangeShiftRequest_ShiftItem `json:"shifts"`
}

type CreatePetitionExchangeShiftRequest_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (r *CreateExchangeShiftRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.CreateExchangeShiftRequest {
	return &petition_exchange_shift_dto.CreateExchangeShiftRequest{
		EmployeeID:  r.EmployeeID,
		Comment:     r.Comment,
		ExchangeDay: r.ExchangeDay.toDomain(),
		User:        user,
	}
}

func (r *CreatePetitionExchangeShiftRequest_DayItem) toDomain() *petition_models.DayItem {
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

func (r *CreatePetitionExchangeShiftRequest_ShiftItem) toDomain() *petition_models.ShiftItem {
	return &petition_models.ShiftItem{
		TimeStart: r.TimeStart,
		TimeEnd:   r.TimeEnd,
		Duration:  r.Duration,
	}
}

func (r *CreateExchangeShiftRequest) Restrict(user *domain.UserIdentity) *CreateExchangeShiftRequest {
	if user.RoleID == employee_entity.RoleOp {
		r.EmployeeID = user.ID
	}
	return r
}

type GetExistPetitionRequest struct {
	ScheduleShiftDayID int `form:"schedule_shift_day_id"`
	EmployeeID         int `form:"employee_id"`
}

func (r *GetExistPetitionRequest) Restrict(user *domain.UserIdentity) *GetExistPetitionRequest {
	if user.RoleID == employee_entity.RoleOp {
		r.EmployeeID = user.ID
	}
	return r
}

func (r *GetExistPetitionRequest) ToDomain() *petition_exchange_shift_dto.GetExistPetitionRequest {
	return (*petition_exchange_shift_dto.GetExistPetitionRequest)(r)
}

type ParticipateRequest struct {
	ID          int                         `uri:"petition_id"`
	ExchangeDay *ParticipateRequest_DayItem `json:"exchange_day"`
}

type ParticipateRequest_DayItem struct {
	ID      int                             `json:"id"`
	Date    types.Date                      `json:"date"`
	DayType int                             `json:"day_type"`
	Shifts  []*ParticipateRequest_ShiftItem `json:"shifts"`
}

type ParticipateRequest_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (r *ParticipateRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.ParticipateRequest {
	return &petition_exchange_shift_dto.ParticipateRequest{
		ID:          r.ID,
		ExchangeDay: r.ExchangeDay.toDomain(),
		User:        user,
	}
}

func (r *ParticipateRequest_DayItem) toDomain() *petition_models.DayItem {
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

func (r *ParticipateRequest_ShiftItem) toDomain() *petition_models.ShiftItem {
	return &petition_models.ShiftItem{
		TimeStart: r.TimeStart,
		TimeEnd:   r.TimeEnd,
		Duration:  r.Duration,
	}
}

type TransitionParticipateRequest struct {
	PetitionID    int `uri:"petition_id"`
	ParticipantID int `uri:"participant_id"`
}

func (r *TransitionParticipateRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.TransitionParticipateRequest {
	return &petition_exchange_shift_dto.TransitionParticipateRequest{
		PetitionID:    r.PetitionID,
		ParticipantID: r.ParticipantID,
		User:          user,
	}
}

type GetExchangeShiftListRequest struct {
	PetitionBeginAt time.Time `form:"petition_begin_at" time_format:"02.01.2006" time_utc:"1"`
	PetitionEndAt   time.Time `form:"petition_end_at" time_format:"02.01.2006" time_utc:"1"`
	ScheduleBeginAt time.Time `form:"schedule_begin_at" time_format:"02.01.2006" time_utc:"1"`
	ScheduleEndAt   time.Time `form:"schedule_end_at" time_format:"02.01.2006" time_utc:"1"`

	PetitionID               int                        `form:"petition_id"`
	StatusIDList             []petition_entity.StatusID `form:"status_id"`
	ParticipateProjectIDList []int                      // TODO Че это?
	ProjectIDList            []int                      `form:"project_id"`
	ProjectGroupIDList       []int                      `form:"project_group_id"`
	AuthorIDList             []int                      `form:"author_id"`
	LocationIDList           []int                      `form:"location_id"`
	IsExchangeParticipant    bool                       `form:"is_exchange_participant"`

	Sorting *struct {
		Field string `form:"sort_field"`
		Type  string `form:"sort_type"`
	}
}

func (r *GetExchangeShiftListRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.GetExchangeShiftListRequest {
	reqData := &petition_exchange_shift_dto.GetExchangeShiftListRequest{
		PetitionBeginAt:          r.PetitionBeginAt,
		PetitionEndAt:            r.PetitionEndAt,
		ScheduleBeginAt:          r.ScheduleBeginAt,
		ScheduleEndAt:            r.ScheduleEndAt,
		PetitionID:               r.PetitionID,
		StatusIDList:             r.StatusIDList,
		ParticipateProjectIDList: r.ParticipateProjectIDList,
		ProjectIDList:            r.ProjectIDList,
		ProjectGroupIDList:       r.ProjectGroupIDList,
		AuthorIDList:             r.AuthorIDList,
		LocationIDList:           r.LocationIDList,
		IsExchangeParticipant:    r.IsExchangeParticipant,
		User:                     user,
	}

	if r.Sorting != nil {
		reqData.Sorting = domain.NewSorting(r.Sorting.Field, r.Sorting.Type)
	}

	return reqData
}

type GetExchangeShiftRequest struct {
	ID int `uri:"petition_id"`
}

func (r *GetExchangeShiftRequest) ToDomain(user *domain.UserIdentity) *petition_exchange_shift_dto.GetExchangeShiftRequest {
	return &petition_exchange_shift_dto.GetExchangeShiftRequest{
		ID:   r.ID,
		User: user,
	}
}
