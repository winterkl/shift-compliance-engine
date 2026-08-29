package petition_router_models

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

type TransitionRequest struct {
	PetitionID      int    `uri:"petition_id"`
	Comment         string `json:"comment"`
	RecipientIDList []int  `json:"recipient_id"`
}

func (r *TransitionRequest) ToDomain(user *domain.UserIdentity) *petition_dto.TransitionRequest {
	return &petition_dto.TransitionRequest{
		PetitionID:      r.PetitionID,
		Comment:         r.Comment,
		RecipientIDList: r.RecipientIDList,
		User:            user,
	}
}

type AddWatchersRequest struct {
	PetitionID    int   `uri:"petition_id"`
	WatcherIDList []int `json:"watcher_id"`
}

func (r *AddWatchersRequest) ToDomain(user *domain.UserIdentity) *petition_dto.AddWatchersRequest {
	return &petition_dto.AddWatchersRequest{
		PetitionID:    r.PetitionID,
		WatcherIDList: r.WatcherIDList,
		User:          user,
	}
}

type AddCommentRequest struct {
	PetitionID int    `uri:"petition_id"`
	Comment    string `json:"comment"`
}

func (r *AddCommentRequest) ToDomain(user *domain.UserIdentity) *petition_dto.AddCommentRequest {
	return &petition_dto.AddCommentRequest{
		PetitionID: r.PetitionID,
		Comment:    r.Comment,
		User:       user,
	}
}

type EditPerformerRequest struct {
	PetitionID  int    `uri:"petition_id"`
	PerformerID int    `json:"performer_id"`
	Comment     string `json:"comment"`
}

func (r *EditPerformerRequest) ToDomain(user *domain.UserIdentity) *petition_dto.EditPerformerRequest {
	return &petition_dto.EditPerformerRequest{
		PetitionID:  r.PetitionID,
		PerformerID: r.PerformerID,
		Comment:     r.Comment,
		User:        user,
	}
}

type EditShiftRequest struct {
	PetitionID int                         `uri:"petition_id"`
	Days       []*EditShiftRequest_DayItem `json:"days"`
}

type EditShiftRequest_DayItem struct {
	ID      int                           `json:"id"`
	Date    types.Date                    `json:"date"`
	DayType int                           `json:"day_type"`
	Shifts  []*EditShiftRequest_ShiftItem `json:"shifts"`
}

type EditShiftRequest_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (r *EditShiftRequest) ToDomain(user *domain.UserIdentity) *petition_dto.EditShiftRequest {
	days := make([]*petition_models.DayItem, len(r.Days))

	for ix := range r.Days {
		days[ix] = r.Days[ix].toDomain()
	}

	return &petition_dto.EditShiftRequest{
		PetitionID: r.PetitionID,
		Days:       days,
		User:       user,
	}
}

func (r *EditShiftRequest_DayItem) toDomain() *petition_models.DayItem {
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

func (r *EditShiftRequest_ShiftItem) toDomain() *petition_models.ShiftItem {
	return &petition_models.ShiftItem{
		TimeStart: r.TimeStart,
		TimeEnd:   r.TimeEnd,
		Duration:  r.Duration,
	}
}

type GetCommentPresetsRequest struct {
	PetitionID   int `uri:"petition_id"`
	TransitionID int `form:"transition_id"`
}

func (r *GetCommentPresetsRequest) ToDomain() *petition_dto.GetCommentPresetsRequest {
	return &petition_dto.GetCommentPresetsRequest{
		PetitionID:   r.PetitionID,
		TransitionID: r.TransitionID,
	}
}

type GetPermissionRequest struct {
	PetitionID int `uri:"petition_id"`
}

func (r *GetPermissionRequest) ToDomain(user *domain.UserIdentity) *petition_dto.GetPermissionRequest {
	return &petition_dto.GetPermissionRequest{
		PetitionID: r.PetitionID,
		User:       user,
	}
}

type RemovePetitionScheduleShiftDayRequest struct {
	PetitionID int `uri:"petition_id"`
	DayID      int `uri:"day_id"`
}

func (r *RemovePetitionScheduleShiftDayRequest) ToDomain(user *domain.UserIdentity) *petition_dto.RemovePetitionScheduleShiftDayRequest {
	return &petition_dto.RemovePetitionScheduleShiftDayRequest{
		PetitionID: r.PetitionID,
		DayID:      r.DayID,
		User:       user,
	}
}

type GetCommentListRequest struct {
	PetitionID int `uri:"petition_id"`
}

func (r *GetCommentListRequest) ToDomain(user *domain.UserIdentity) *petition_dto.GetCommentListRequest {
	return &petition_dto.GetCommentListRequest{
		PetitionID: r.PetitionID,
		User:       user,
	}
}

type EditCommentRequest struct {
	CommentID int    `uri:"comment_id"`
	Comment   string `json:"comment"`
}

func (r *EditCommentRequest) ToDomain(user *domain.UserIdentity) *petition_dto.EditCommentRequest {
	return &petition_dto.EditCommentRequest{
		CommentID: r.CommentID,
		Comment:   r.Comment,
		User:      user,
	}
}

type DeleteCommentRequest struct {
	CommentID int `uri:"comment_id"`
	User      *domain.UserIdentity
}

func (r *DeleteCommentRequest) ToDomain(user *domain.UserIdentity) *petition_dto.DeleteCommentRequest {
	return &petition_dto.DeleteCommentRequest{
		CommentID: r.CommentID,
		User:      user,
	}
}
