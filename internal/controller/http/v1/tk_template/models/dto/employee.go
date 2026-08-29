package tk_template_router_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_dto "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type SaveEmployeeTKTemplateRequest struct {
	EmployeeID int                                    `uri:"employee_id"`
	TypeID     *int                                   `json:"tk_type_id"`
	Setting    *SaveEmployeeTKTemplateRequest_Setting `json:"setting"`
}

func (reqData *SaveEmployeeTKTemplateRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.SaveEmployeeTKTemplateRequest {
	return &tk_template_dto.SaveEmployeeTKTemplateRequest{
		EmployeeID: reqData.EmployeeID,
		TypeID:     reqData.TypeID,
		Setting:    reqData.Setting.toDomain(),
		User:       user,
	}
}

type SaveEmployeeTKTemplateRequest_Setting struct {
	ShiftDuration  *SaveEmployeeTKTemplateRequest_Regulation `json:"shift_duration"`
	InterShiftRest *SaveEmployeeTKTemplateRequest_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                      `json:"hours_per_week"`
	ContinuousRest *int                                      `json:"continuous_rest"`
}

func (reqData *SaveEmployeeTKTemplateRequest_Setting) toDomain() *tk_template_dto.SaveEmployeeTKTemplateRequest_Setting {
	if reqData == nil {
		return nil
	}

	return &tk_template_dto.SaveEmployeeTKTemplateRequest_Setting{
		ShiftDuration:  reqData.ShiftDuration.toDomain(),
		InterShiftRest: reqData.InterShiftRest.toDomain(),
		HoursPerWeek:   reqData.HoursPerWeek,
		ContinuousRest: reqData.ContinuousRest,
	}
}

type SaveEmployeeTKTemplateRequest_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func (reqData *SaveEmployeeTKTemplateRequest_Regulation) toDomain() *tk_template_dto.SaveEmployeeTKTemplateRequest_Regulation {
	return (*tk_template_dto.SaveEmployeeTKTemplateRequest_Regulation)(reqData)
}

type GetEmployeeTKTemplateRequest struct {
	TypeID     int `uri:"tk_type_id"`
	EmployeeID int `uri:"employee_id"`
}

func (reqData *GetEmployeeTKTemplateRequest) ToDomain() *tk_template_dto.GetEmployeeTKTemplateRequest {
	return (*tk_template_dto.GetEmployeeTKTemplateRequest)(reqData)
}

type GetEmployeeActualTKTemplateRequest struct {
	EmployeeID int `uri:"employee_id"`
}

func (reqData *GetEmployeeActualTKTemplateRequest) ToDomain() *tk_template_dto.GetEmployeeActualTKTemplateRequest {
	return (*tk_template_dto.GetEmployeeActualTKTemplateRequest)(reqData)
}

type SaveEmployeeTKTemplateWorkBalanceRequest struct {
	TypeID     int                                               `uri:"tk_type_id"`
	EmployeeID int                                               `uri:"employee_id"`
	Year       int                                               `json:"year"`
	Hours      []*SaveEmployeeTKTemplateWorkBalanceRequest_Hours `json:"hours"`
}

func (reqData *SaveEmployeeTKTemplateWorkBalanceRequest) ToDomain(user *domain.UserIdentity) *tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest {
	hours := make([]*tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest_Hours, len(reqData.Hours))
	for ix := range reqData.Hours {
		hours[ix] = reqData.Hours[ix].toDomain()
	}

	return &tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest{
		TypeID:     reqData.TypeID,
		EmployeeID: reqData.EmployeeID,
		Year:       reqData.Year,
		Hours:      hours,
		User:       user,
	}
}

type SaveEmployeeTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func (reqData *SaveEmployeeTKTemplateWorkBalanceRequest_Hours) toDomain() *tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest_Hours {
	return (*tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest_Hours)(reqData)
}

type GetEmployeeTKTemplateWorkBalanceRequest struct {
	TypeID     int `uri:"tk_type_id"`
	EmployeeID int `uri:"employee_id"`
	Year       int `form:"year"`
}

func (reqData *GetEmployeeTKTemplateWorkBalanceRequest) ToDomain() *tk_template_dto.GetEmployeeTKTemplateWorkBalanceRequest {
	return (*tk_template_dto.GetEmployeeTKTemplateWorkBalanceRequest)(reqData)
}
