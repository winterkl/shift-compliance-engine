package tk_template_router_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_dto "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type CreateTKTemplateRequest struct {
	TypeTitle      string                              `json:"type_title"`
	ShiftDuration  *CreateTKTemplateRequest_Regulation `json:"shift_duration"`
	InterShiftRest *CreateTKTemplateRequest_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                `json:"hours_per_week"`
	ContinuousRest *int                                `json:"continuous_rest"`
}

func (reqData *CreateTKTemplateRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.CreateTKTemplateRequest {
	return &tk_template_dto.CreateTKTemplateRequest{
		TypeTitle:      reqData.TypeTitle,
		ShiftDuration:  reqData.ShiftDuration.toDomain(),
		InterShiftRest: reqData.InterShiftRest.toDomain(),
		HoursPerWeek:   reqData.HoursPerWeek,
		ContinuousRest: reqData.ContinuousRest,
		User:           user,
	}
}

type CreateTKTemplateRequest_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func (reqData *CreateTKTemplateRequest_Regulation) toDomain() *tk_template_dto.CreateTKTemplateRequest_Regulation {
	return (*tk_template_dto.CreateTKTemplateRequest_Regulation)(reqData)
}

type UpdateTKTemplateRequest struct {
	TypeID         int                                 `uri:"tk_type_id"`
	TypeTitle      string                              `json:"type_title"`
	ShiftDuration  *UpdateTKTemplateRequest_Regulation `json:"shift_duration"`
	InterShiftRest *UpdateTKTemplateRequest_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                `json:"hours_per_week"`
	ContinuousRest *int                                `json:"continuous_rest"`
}

func (reqData *UpdateTKTemplateRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.UpdateTKTemplateRequest {
	return &tk_template_dto.UpdateTKTemplateRequest{
		TypeID:         reqData.TypeID,
		TypeTitle:      reqData.TypeTitle,
		ShiftDuration:  reqData.ShiftDuration.toDomain(),
		InterShiftRest: reqData.InterShiftRest.toDomain(),
		HoursPerWeek:   reqData.HoursPerWeek,
		ContinuousRest: reqData.ContinuousRest,
		User:           user,
	}
}

type UpdateTKTemplateRequest_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func (reqData *UpdateTKTemplateRequest_Regulation) toDomain() *tk_template_dto.UpdateTKTemplateRequest_Regulation {
	return (*tk_template_dto.UpdateTKTemplateRequest_Regulation)(reqData)
}

type GetTKTemplateRequest struct {
	TypeID int `uri:"tk_type_id"`
}

func (reqData *GetTKTemplateRequest) ToDomain() *tk_template_dto.GetTKTemplateRequest {
	return (*tk_template_dto.GetTKTemplateRequest)(reqData)
}

type DeleteTKTemplateRequest struct {
	TKTypeID int `uri:"tk_type_id"`
}

func (reqData *DeleteTKTemplateRequest) ToDomain() *tk_template_dto.DeleteTKTemplateRequest {
	return (*tk_template_dto.DeleteTKTemplateRequest)(reqData)
}

type SaveTKTemplateWorkBalanceRequest struct {
	TKTypeID int                                       `uri:"tk_type_id"`
	Year     int                                       `json:"year"`
	Hours    []*SaveTKTemplateWorkBalanceRequest_Hours `json:"hours"`
}

func (reqData *SaveTKTemplateWorkBalanceRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.SaveTKTemplateWorkBalanceRequest {
	hours := make([]*tk_template_dto.SaveTKTemplateWorkBalanceRequest_Hours, len(reqData.Hours))
	for ix := range reqData.Hours {
		hours[ix] = reqData.Hours[ix].toDomain()
	}

	return &tk_template_dto.SaveTKTemplateWorkBalanceRequest{
		TKTypeID: reqData.TKTypeID,
		Year:     reqData.Year,
		Hours:    hours,
		User:     user,
	}
}

type SaveTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func (reqData *SaveTKTemplateWorkBalanceRequest_Hours) toDomain() *tk_template_dto.SaveTKTemplateWorkBalanceRequest_Hours {
	return (*tk_template_dto.SaveTKTemplateWorkBalanceRequest_Hours)(reqData)
}

type GetTKTemplateWorkBalanceRequest struct {
	TKTypeID int `uri:"tk_type_id"`
	Year     int `form:"year"`
}

func (reqData *GetTKTemplateWorkBalanceRequest) ToDomain() *tk_template_dto.GetTKTemplateWorkBalanceRequest {
	return (*tk_template_dto.GetTKTemplateWorkBalanceRequest)(reqData)
}
