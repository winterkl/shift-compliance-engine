package tk_template_dto

import (
	"slices"
	"sort"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type SaveEmployeeTKTemplateRequest struct {
	EmployeeID int
	TypeID     *int
	Setting    *SaveEmployeeTKTemplateRequest_Setting
	User       *domain.UserIdentity
}

type SaveEmployeeTKTemplateRequest_Setting struct {
	ShiftDuration  *SaveEmployeeTKTemplateRequest_Regulation
	InterShiftRest *SaveEmployeeTKTemplateRequest_Regulation
	HoursPerWeek   *int
	ContinuousRest *int
}

type SaveEmployeeTKTemplateRequest_Regulation struct {
	Value    *int
	IsCancel bool
}

func (reqData *SaveEmployeeTKTemplateRequest) Validate() error {
	const (
		fieldEmployeeID = "id"
		fieldTypeID     = "tk_type_id"
	)

	if reqData.EmployeeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldEmployeeID,
		}
	}

	if reqData.TypeID != nil && *reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	return nil
}

func (reqData *SaveEmployeeTKTemplateRequest) ToEntity(settingID int) *tk_template_entity.TKEmployeeTemplate {
	return &tk_template_entity.TKEmployeeTemplate{
		EmployeeID:  reqData.EmployeeID,
		TKSettingID: settingID,
	}
}

func (reqData *SaveEmployeeTKTemplateRequest_Setting) ToEntity() *tk_template_entity.TKSetting {
	tkSetting := &tk_template_entity.TKSetting{
		HoursPerWeek:   reqData.HoursPerWeek,
		ContinuousRest: reqData.ContinuousRest,
	}

	if reqData.ShiftDuration != nil {
		tkSetting.ShiftDuration = reqData.ShiftDuration.Value
		tkSetting.IsCancelShiftDuration = reqData.ShiftDuration.IsCancel
	}

	if reqData.InterShiftRest != nil {
		tkSetting.InterShiftRest = reqData.InterShiftRest.Value
		tkSetting.IsCancelInterShiftRest = reqData.InterShiftRest.IsCancel
	}

	return tkSetting
}

type GetEmployeeTKTemplateRequest struct {
	TypeID     int
	EmployeeID int
}

func (reqData *GetEmployeeTKTemplateRequest) Validate() error {
	const (
		fieldEmployeeID = "id"
		fieldTypeID     = "tk_type_id"
	)

	if reqData.EmployeeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldEmployeeID,
		}
	}

	if reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	return nil
}

type GetEmployeeTKTemplateResponse struct {
	TypeID       int                                     `json:"tk_type_id"`
	Title        string                                  `json:"title"`
	Settings     *GetEmployeeTKTemplateResponse_Settings `json:"settings"`
	IsIndividual bool                                    `json:"is_individual"`
}

type GetEmployeeTKTemplateResponse_Settings struct {
	ShiftDuration  *GetEmployeeTKTemplateResponse_Regulation `json:"shift_duration"`
	InterShiftRest *GetEmployeeTKTemplateResponse_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                      `json:"hours_per_week"`
	ContinuousRest *int                                      `json:"continuous_rest"`
}

type GetEmployeeTKTemplateResponse_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func NewGetEmployeeTKTemplateResponse(tk *tk_template_entity.TKEmployeeTemplate, empTKType, tkType *tk_template_entity.TKType) *GetEmployeeTKTemplateResponse {
	if tk == nil || empTKType == nil || empTKType.ID != tkType.ID {
		return &GetEmployeeTKTemplateResponse{
			TypeID:       tkType.ID,
			Title:        tkType.Title,
			IsIndividual: false,
		}
	}

	return &GetEmployeeTKTemplateResponse{
		TypeID: empTKType.ID,
		Title:  empTKType.Title,
		Settings: &GetEmployeeTKTemplateResponse_Settings{
			ShiftDuration: &GetEmployeeTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.ShiftDuration,
				IsCancel: tk.TKSetting.IsCancelShiftDuration,
			},
			InterShiftRest: &GetEmployeeTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.InterShiftRest,
				IsCancel: tk.TKSetting.IsCancelInterShiftRest,
			},
			HoursPerWeek:   tk.TKSetting.HoursPerWeek,
			ContinuousRest: tk.TKSetting.ContinuousRest,
		},
		IsIndividual: true,
	}
}

type GetEmployeeActualTKTemplateRequest struct {
	EmployeeID int
}

func (reqData *GetEmployeeActualTKTemplateRequest) Validate() error {
	const (
		fieldEmployeeID = "id"
	)

	if reqData.EmployeeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldEmployeeID,
		}
	}

	return nil
}

type GetEmployeeActualTKTemplateResponse struct {
	TypeID   int                                           `json:"tk_type_id"`
	Settings *GetEmployeeActualTKTemplateResponse_Settings `json:"settings"`
}

type GetEmployeeActualTKTemplateResponse_Settings struct {
	ShiftDuration  *GetEmployeeActualTKTemplateResponse_Regulation `json:"shift_duration"`
	InterShiftRest *GetEmployeeActualTKTemplateResponse_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                            `json:"hours_per_week"`
	ContinuousRest *int                                            `json:"continuous_rest"`
}

type GetEmployeeActualTKTemplateResponse_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

func NewGetEmployeeActualTKTemplateResponse(tk *tk_template_entity.TKEmployeeTemplate, empTKType *tk_template_entity.TKType) *GetEmployeeActualTKTemplateResponse {
	return &GetEmployeeActualTKTemplateResponse{
		TypeID: empTKType.ID,
		Settings: &GetEmployeeActualTKTemplateResponse_Settings{
			ShiftDuration: &GetEmployeeActualTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.ShiftDuration,
				IsCancel: tk.TKSetting.IsCancelShiftDuration,
			},
			InterShiftRest: &GetEmployeeActualTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.InterShiftRest,
				IsCancel: tk.TKSetting.IsCancelInterShiftRest,
			},
			HoursPerWeek:   tk.TKSetting.HoursPerWeek,
			ContinuousRest: tk.TKSetting.ContinuousRest,
		},
	}
}

type SaveEmployeeTKTemplateWorkBalanceRequest struct {
	TypeID     int
	EmployeeID int
	Year       int
	Hours      []*SaveEmployeeTKTemplateWorkBalanceRequest_Hours
	User       *domain.UserIdentity
}

type SaveEmployeeTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month
	OverHours  *int
	UnderHours *int
}

func (reqData *SaveEmployeeTKTemplateWorkBalanceRequest) Validate() error {
	const (
		fieldTypeID     = "tk_type_id"
		fieldEmployeeID = "id"
		fieldYear       = "year"
		fieldHours      = "hours"
		fieldMonth      = "month"
	)

	if reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	if reqData.EmployeeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldEmployeeID,
		}
	}

	if reqData.Year <= 0 {
		return &apperrors.IsRequired{
			Field: fieldYear,
		}
	}

	if len(reqData.Hours) < 12 {
		return &apperrors.IsRequired{
			Field: fieldHours,
		}
	}

	for ix := range reqData.Hours {
		if !slices.Contains(date.Months, reqData.Hours[ix].Month) {
			return &apperrors.InvalidValue{
				Field: fieldMonth,
			}
		}
	}

	return nil
}

func (reqData *SaveEmployeeTKTemplateWorkBalanceRequest) ToEntities(settingID int) []*tk_template_entity.TKSettingWorkBalance {
	list := make([]*tk_template_entity.TKSettingWorkBalance, len(reqData.Hours))
	for ix := range reqData.Hours {
		list[ix] = &tk_template_entity.TKSettingWorkBalance{
			TKSettingID: settingID,
			Year:        reqData.Year,
			Month:       reqData.Hours[ix].Month,
			OverHours:   reqData.Hours[ix].OverHours,
			UnderHours:  reqData.Hours[ix].UnderHours,
		}
	}

	return list
}

type GetEmployeeTKTemplateWorkBalanceRequest struct {
	TypeID     int
	EmployeeID int
	Year       int
}

type GetEmployeeTKTemplateWorkBalanceResponse struct {
	TypeID int                                               `json:"tk_type_id"`
	Year   int                                               `json:"year"`
	Hours  []*GetEmployeeTKTemplateWorkBalanceResponse_Hours `json:"hours"`
}

type GetEmployeeTKTemplateWorkBalanceResponse_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func NewGetEmployeeTKTemplateWorkBalanceResponse(wb []*tk_template_entity.TKSettingWorkBalance, typeID, year int) *GetEmployeeTKTemplateWorkBalanceResponse {
	hours := make([]*GetEmployeeTKTemplateWorkBalanceResponse_Hours, len(wb))
	sort.Slice(wb, func(i, j int) bool {
		return wb[i].Month < wb[j].Month
	})
	for ix := range wb {
		hours[ix] = &GetEmployeeTKTemplateWorkBalanceResponse_Hours{
			Month:      wb[ix].Month,
			OverHours:  wb[ix].OverHours,
			UnderHours: wb[ix].UnderHours,
		}
	}

	return &GetEmployeeTKTemplateWorkBalanceResponse{
		TypeID: typeID,
		Year:   year,
		Hours:  hours,
	}
}

func NewGetSelectEmployeeTKTemplate(tkList []*tk_template_entity.TKEmployeeTemplate) []*domain.SelectItemDTO {
	list := make([]*domain.SelectItemDTO, len(tkList))
	for ix := range tkList {
		list[ix] = &domain.SelectItemDTO{
			ID:    tkList[ix].Employee.ID,
			Title: tkList[ix].Employee.Fio,
		}
	}

	return list
}
