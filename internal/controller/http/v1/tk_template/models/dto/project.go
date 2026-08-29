package tk_template_router_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_dto "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type SaveProjectTKTemplateRequest struct {
	ProjectID    int                                   `uri:"project_id"`
	TypeID       int                                   `json:"tk_type_id"`
	Setting      *SaveProjectTKTemplateRequest_Setting `json:"setting"`
	IsIndividual bool                                  `json:"is_individual"`
}

func (reqData *SaveProjectTKTemplateRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.SaveProjectTKTemplateRequest {
	return &tk_template_dto.SaveProjectTKTemplateRequest{
		ProjectID:    reqData.ProjectID,
		TypeID:       reqData.TypeID,
		Setting:      reqData.Setting.toDomain(),
		IsIndividual: reqData.IsIndividual,
		User:         user,
	}
}

type SaveProjectTKTemplateRequest_Setting struct {
	ShiftDuration  *SaveProjectTKTemplateRequest_Regulation `json:"shift_duration"`
	InterShiftRest *SaveProjectTKTemplateRequest_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                     `json:"hours_per_week"`
	ContinuousRest *int                                     `json:"continuous_rest"`
}

func (reqData *SaveProjectTKTemplateRequest_Setting) toDomain() *tk_template_dto.SaveProjectTKTemplateRequest_Setting {
	if reqData == nil {
		return nil
	}

	return &tk_template_dto.SaveProjectTKTemplateRequest_Setting{
		ShiftDuration:  reqData.ShiftDuration.toDomain(),
		InterShiftRest: reqData.InterShiftRest.toDomain(),
		HoursPerWeek:   reqData.HoursPerWeek,
		ContinuousRest: reqData.ContinuousRest,
	}
}

type SaveProjectTKTemplateRequest_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func (reqData *SaveProjectTKTemplateRequest_Regulation) toDomain() *tk_template_dto.SaveProjectTKTemplateRequest_Regulation {
	return (*tk_template_dto.SaveProjectTKTemplateRequest_Regulation)(reqData)
}

type GetProjectTKTemplateRequest struct {
	TypeID    int `uri:"tk_type_id"`
	ProjectID int `uri:"project_id"`
}

func (reqData *GetProjectTKTemplateRequest) ToDomain() *tk_template_dto.GetProjectTKTemplateRequest {
	return (*tk_template_dto.GetProjectTKTemplateRequest)(reqData)
}

type GetSelectProjectTKTemplate struct {
	TypeID int `uri:"tk_type_id"`
}

func (reqData *GetSelectProjectTKTemplate) ToDomain() *tk_template_dto.GetSelectProjectTKTemplate {
	return (*tk_template_dto.GetSelectProjectTKTemplate)(reqData)
}

type SaveProjectTKTemplateWorkBalanceRequest struct {
	TypeID    int                                              `uri:"tk_type_id"`
	ProjectID int                                              `uri:"project_id"`
	Year      int                                              `json:"year"`
	Hours     []*SaveProjectTKTemplateWorkBalanceRequest_Hours `json:"hours"`
}

func (reqData *SaveProjectTKTemplateWorkBalanceRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest {
	hours := make([]*tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest_Hours, len(reqData.Hours))
	for ix := range reqData.Hours {
		hours[ix] = reqData.Hours[ix].toDomain()
	}

	return &tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest{
		TypeID:    reqData.TypeID,
		ProjectID: reqData.ProjectID,
		Year:      reqData.Year,
		Hours:     hours,
		User:      user,
	}
}

type SaveProjectTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func (reqData *SaveProjectTKTemplateWorkBalanceRequest_Hours) toDomain() *tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest_Hours {
	return (*tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest_Hours)(reqData)
}

type GetProjectTKTemplateWorkBalanceRequest struct {
	TypeID    int `uri:"tk_type_id"`
	ProjectID int `uri:"project_id"`
	Year      int `form:"year"`
}

func (reqData *GetProjectTKTemplateWorkBalanceRequest) ToDomain() *tk_template_dto.GetProjectTKTemplateWorkBalanceRequest {
	return (*tk_template_dto.GetProjectTKTemplateWorkBalanceRequest)(reqData)
}
