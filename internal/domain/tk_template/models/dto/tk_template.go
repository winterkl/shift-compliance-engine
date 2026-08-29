package tk_template_dto

import (
	"slices"
	"sort"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type CreateTKTemplateRequest struct {
	TypeTitle      string
	ShiftDuration  *CreateTKTemplateRequest_Regulation
	InterShiftRest *CreateTKTemplateRequest_Regulation
	HoursPerWeek   *int
	ContinuousRest *int
	User           *domain.UserIdentity
}

type CreateTKTemplateRequest_Regulation struct {
	Value    *int
	IsCancel bool
}

func (reqData *CreateTKTemplateRequest) Validate() error {
	const (
		fieldTypeTitle = "type_title"
	)

	if reqData.TypeTitle == "" {
		return &apperrors.IsRequired{
			Field: fieldTypeTitle,
		}
	}

	return nil
}

func (reqData *CreateTKTemplateRequest) ToTypeEntity() *tk_template_entity.TKType {
	return &tk_template_entity.TKType{
		Title: reqData.TypeTitle,
	}
}

func (reqData *CreateTKTemplateRequest) ToTemplateEntity() *tk_template_entity.TKTemplate {
	return &tk_template_entity.TKTemplate{
		TKSetting: reqData.ToSettingEntity(),
	}
}

func (reqData *CreateTKTemplateRequest) ToSettingEntity() *tk_template_entity.TKSetting {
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

type UpdateTKTemplateRequest struct {
	TypeID         int
	TypeTitle      string
	ShiftDuration  *UpdateTKTemplateRequest_Regulation
	InterShiftRest *UpdateTKTemplateRequest_Regulation
	HoursPerWeek   *int
	ContinuousRest *int
	User           *domain.UserIdentity
}

type UpdateTKTemplateRequest_Regulation struct {
	Value    *int
	IsCancel bool
}

func (reqData *UpdateTKTemplateRequest) Validate() error {
	const (
		fieldTypeID    = "tk_type_id"
		fieldTypeTitle = "type_title"
	)

	if reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	if reqData.TypeTitle == "" {
		return &apperrors.IsRequired{
			Field: fieldTypeTitle,
		}
	}

	return nil
}

func (reqData *UpdateTKTemplateRequest) ToTypeEntity() *tk_template_entity.TKType {
	return &tk_template_entity.TKType{
		ID:    reqData.TypeID,
		Title: reqData.TypeTitle,
	}
}

func (reqData *UpdateTKTemplateRequest) ToTemplateEntity() *tk_template_entity.TKTemplate {
	return &tk_template_entity.TKTemplate{
		TKTypeID:  reqData.TypeID,
		TKSetting: reqData.ToSettingEntity(),
	}
}

func (reqData *UpdateTKTemplateRequest) ToSettingEntity() *tk_template_entity.TKSetting {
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

type GetTKTemplateRequest struct {
	TypeID int
}

type GetTKTemplateResponse struct {
	TypeID         int                               `json:"tk_type_id"`
	Title          string                            `json:"title"`
	ShiftDuration  *GetTKTemplateResponse_Regulation `json:"shift_duration"`
	InterShiftRest *GetTKTemplateResponse_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                              `json:"hours_per_week"`
	ContinuousRest *int                              `json:"continuous_rest"`
}

type GetTKTemplateResponse_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

type GetTKTemplateResponse_DayType struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func NewGetTKTemplateResponse(tk *tk_template_entity.TKTemplate) *GetTKTemplateResponse {
	return &GetTKTemplateResponse{
		TypeID: tk.TKTypeID,
		Title:  tk.TKType.Title,
		ShiftDuration: &GetTKTemplateResponse_Regulation{
			Value:    tk.TKSetting.ShiftDuration,
			IsCancel: tk.TKSetting.IsCancelShiftDuration,
		},
		InterShiftRest: &GetTKTemplateResponse_Regulation{
			Value:    tk.TKSetting.InterShiftRest,
			IsCancel: tk.TKSetting.IsCancelInterShiftRest,
		},
		HoursPerWeek:   tk.TKSetting.HoursPerWeek,
		ContinuousRest: tk.TKSetting.ContinuousRest,
	}
}

func NewSelectTKTypesResponse(tkTypes []*tk_template_entity.TKType) []*domain.SelectItemDTO {
	list := make([]*domain.SelectItemDTO, len(tkTypes))
	for ix := range tkTypes {
		list[ix] = &domain.SelectItemDTO{
			ID:    tkTypes[ix].ID,
			Title: tkTypes[ix].Title,
		}
	}

	return list
}

type DeleteTKTemplateRequest struct {
	TKTypeID int
}

type SaveTKTemplateWorkBalanceRequest struct {
	TKTypeID int
	Year     int
	Hours    []*SaveTKTemplateWorkBalanceRequest_Hours
	User     *domain.UserIdentity
}

type SaveTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month
	OverHours  *int
	UnderHours *int
}

func (reqData *SaveTKTemplateWorkBalanceRequest) Validate() error {
	const (
		fieldTKTypeID = "tk_type_id"
		fieldYear     = "year"
		fieldHours    = "hours"
		fieldMonth    = "month"
	)

	if reqData.TKTypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTKTypeID,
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

func (reqData *SaveTKTemplateWorkBalanceRequest) ToEntities(settingID int) []*tk_template_entity.TKSettingWorkBalance {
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

type GetTKTemplateWorkBalanceRequest struct {
	TKTypeID int
	Year     int
}

type GetTKTemplateWorkBalanceResponse struct {
	TKTypeID int                                       `json:"tk_type_id"`
	Year     int                                       `json:"year"`
	Hours    []*GetTKTemplateWorkBalanceResponse_Hours `json:"hours"`
}

type GetTKTemplateWorkBalanceResponse_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func NewGetTKTemplateWorkBalanceResponse(wb []*tk_template_entity.TKSettingWorkBalance, typeID, year int) *GetTKTemplateWorkBalanceResponse {
	hours := make([]*GetTKTemplateWorkBalanceResponse_Hours, len(wb))
	sort.Slice(wb, func(i, j int) bool {
		return wb[i].Month < wb[j].Month
	})
	for ix := range wb {
		hours[ix] = &GetTKTemplateWorkBalanceResponse_Hours{
			Month:      wb[ix].Month,
			OverHours:  wb[ix].OverHours,
			UnderHours: wb[ix].UnderHours,
		}
	}

	return &GetTKTemplateWorkBalanceResponse{
		TKTypeID: typeID,
		Year:     year,
		Hours:    hours,
	}
}

type GetTKTypeListResponse struct {
	ID    int    `json:"tk_type_id"`
	Title string `json:"title"`
}

func NewGetTKTypeListResponse(types []*tk_template_entity.TKType) []*GetTKTypeListResponse {
	list := make([]*GetTKTypeListResponse, len(types))

	for ix := range types {
		list[ix] = &GetTKTypeListResponse{
			ID:    types[ix].ID,
			Title: types[ix].Title,
		}
	}

	return list
}
