package petition_router_models

import (
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

type CheckEmployeeSchemeRequest struct {
	Begin          time.Time `form:"begin" time_format:"02.01.2006 15:04" time_utc:"1"`
	End            time.Time `form:"end" time_format:"02.01.2006 15:04" time_utc:"1"`
	EmployeeIDList []int     `form:"employee_id"`
}

func (reqData *CheckEmployeeSchemeRequest) ToDomain() *dto.CheckEmployeeSchemeRequest {
	return &dto.CheckEmployeeSchemeRequest{
		Begin:          reqData.Begin,
		End:            reqData.End,
		EmployeeIDList: reqData.EmployeeIDList,
	}
}

type CreatePlannedActivityRequest struct {
	EmployeeIDList []int                                `json:"employee_id"`
	Items          []*CreatePlannedActivityRequest_Item `json:"items"`
}

type CreatePlannedActivityRequest_Item struct {
	Begin       types.DateTime `json:"begin"`
	End         types.DateTime `json:"end"`
	EventTypeID int            `json:"event_type_id"`
}

func (reqData *CreatePlannedActivityRequest) ToDomain(user *domain.UserIdentity) *dto.CreatePlannedActivityRequest {
	items := make([]*dto.CreatePlannedActivityRequest_Item, len(reqData.Items))
	for ix := range reqData.Items {
		items[ix] = reqData.Items[ix].toDomain()
	}

	return &dto.CreatePlannedActivityRequest{
		EmployeeIDList: reqData.EmployeeIDList,
		Items:          items,
		User:           user,
	}
}

func (reqData *CreatePlannedActivityRequest_Item) toDomain() *dto.CreatePlannedActivityRequest_Item {
	return &dto.CreatePlannedActivityRequest_Item{
		Begin:       reqData.Begin,
		End:         reqData.End,
		EventTypeID: reqData.EventTypeID,
	}
}

type GetPlannedActivityListRequest struct {
	Begin           time.Time `form:"begin" time_format:"02.01.2006" time_utc:"1"`
	End             time.Time `form:"end" time_format:"02.01.2006" time_utc:"1"`
	PetitionIDList  []int     `form:"petition_id"`
	StatusIDList    []int     `form:"status_id"`
	EventTypeIDList []int     `form:"event_type_id"`
	AuthorIDList    []int     `form:"author_id"`
	PerformerIDList []int     `form:"performer_id"`

	Sorting *struct {
		Field string `form:"sort_field"`
		Type  string `form:"sort_type"`
	}
}

func (r *GetPlannedActivityListRequest) ToDomain(user *domain.UserIdentity) *dto.GetPlannedActivityListRequest {
	reqData := &dto.GetPlannedActivityListRequest{
		Begin:           r.Begin,
		End:             r.End,
		PetitionIDList:  r.PetitionIDList,
		StatusIDList:    r.StatusIDList,
		EventTypeIDList: r.EventTypeIDList,
		AuthorIDList:    r.AuthorIDList,
		PerformerIDList: r.PerformerIDList,
		User:            user,
	}

	if r.Sorting != nil {
		reqData.Sorting = domain.NewSorting(r.Sorting.Field, r.Sorting.Type)
	}

	return reqData
}

type GetPlannedActivityRequest struct {
	PetitionID int `uri:"petition_id"`
}

func (reqData *GetPlannedActivityRequest) ToDomain(user *domain.UserIdentity) *dto.GetPlannedActivityRequest {
	return &dto.GetPlannedActivityRequest{
		PetitionID: reqData.PetitionID,
		User:       user,
	}
}

type DeletePlannedActivityRequest struct {
	EventID    int `uri:"planned_activity_id"`
	EmployeeID int `uri:"employee_id"`
}

func (reqData *DeletePlannedActivityRequest) ToDomain() *dto.DeletePlannedActivityRequest {
	return (*dto.DeletePlannedActivityRequest)(reqData)
}
