package tk_template_dto

import (
	"slices"
	"sort"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/date"
)

type SaveProjectTKTemplateRequest struct {
	ProjectID    int
	TypeID       int
	Setting      *SaveProjectTKTemplateRequest_Setting
	IsIndividual bool
	User         *domain.UserIdentity
}

type SaveProjectTKTemplateRequest_Setting struct {
	ShiftDuration  *SaveProjectTKTemplateRequest_Regulation
	InterShiftRest *SaveProjectTKTemplateRequest_Regulation
	HoursPerWeek   *int
	ContinuousRest *int
}

type SaveProjectTKTemplateRequest_Regulation struct {
	Value    *int
	IsCancel bool
}

func (reqData *SaveProjectTKTemplateRequest) Validate() error {
	const (
		fieldProjectID = "id"
		fieldTypeID    = "tk_type_id"
	)

	if reqData.ProjectID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldProjectID,
		}
	}

	if reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	return nil
}

func (reqData *SaveProjectTKTemplateRequest) ToEntity(settingID int) *tk_template_entity.TKProjectTemplate {
	return &tk_template_entity.TKProjectTemplate{
		ProjectID:   reqData.ProjectID,
		TKTypeID:    reqData.TypeID,
		TKSettingID: settingID,
	}
}

func (reqData *SaveProjectTKTemplateRequest_Setting) ToEntity() *tk_template_entity.TKSetting {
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

type GetProjectTKTemplateRequest struct {
	TypeID    int
	ProjectID int
}

type GetProjectTKTemplateResponse struct {
	TypeID       int                                    `json:"tk_type_id"`
	Title        string                                 `json:"title"`
	Settings     *GetProjectTKTemplateResponse_Settings `json:"settings"`
	IsIndividual bool                                   `json:"is_individual"`
}

type GetProjectTKTemplateResponse_Settings struct {
	ShiftDuration  *GetProjectTKTemplateResponse_Regulation `json:"shift_duration"`
	InterShiftRest *GetProjectTKTemplateResponse_Regulation `json:"inter_shift_rest"`
	HoursPerWeek   *int                                     `json:"hours_per_week"`
	ContinuousRest *int                                     `json:"continuous_rest"`
}

type GetProjectTKTemplateResponse_Regulation struct {
	Value    *int `json:"value"`
	IsCancel bool `json:"is_cancel"`
}

type GetProjectTKTemplateResponse_DayType struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func NewGetProjectTKTemplateResponse(tk *tk_template_entity.TKProjectTemplate, tkType *tk_template_entity.TKType) *GetProjectTKTemplateResponse {
	if tk == nil {
		return &GetProjectTKTemplateResponse{
			TypeID:       tkType.ID,
			Title:        tkType.Title,
			IsIndividual: false,
		}
	}

	return &GetProjectTKTemplateResponse{
		TypeID: tkType.ID,
		Title:  tkType.Title,
		Settings: &GetProjectTKTemplateResponse_Settings{
			ShiftDuration: &GetProjectTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.ShiftDuration,
				IsCancel: tk.TKSetting.IsCancelShiftDuration,
			},
			InterShiftRest: &GetProjectTKTemplateResponse_Regulation{
				Value:    tk.TKSetting.InterShiftRest,
				IsCancel: tk.TKSetting.IsCancelInterShiftRest,
			},
			HoursPerWeek:   tk.TKSetting.HoursPerWeek,
			ContinuousRest: tk.TKSetting.ContinuousRest,
		},
		IsIndividual: true,
	}
}

type GetSelectProjectTKTemplate struct {
	TypeID int
}

func NewGetSelectProjectTKTemplate(tkList []*tk_template_entity.TKProjectTemplate) []*domain.SelectItemDTO {
	list := make([]*domain.SelectItemDTO, len(tkList))
	for ix := range tkList {
		list[ix] = &domain.SelectItemDTO{
			ID:    tkList[ix].Project.ID,
			Title: tkList[ix].Project.Title,
		}
	}

	return list
}

type SaveProjectTKTemplateWorkBalanceRequest struct {
	TypeID    int
	ProjectID int
	Year      int
	Hours     []*SaveProjectTKTemplateWorkBalanceRequest_Hours
	User      *domain.UserIdentity
}

type SaveProjectTKTemplateWorkBalanceRequest_Hours struct {
	Month      date.Month
	OverHours  *int
	UnderHours *int
}

func (reqData *SaveProjectTKTemplateWorkBalanceRequest) Validate() error {
	const (
		fieldTypeID    = "tk_type_id"
		fieldProjectID = "id"
		fieldYear      = "year"
		fieldHours     = "hours"
		fieldMonth     = "month"
	)

	if reqData.TypeID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldTypeID,
		}
	}

	if reqData.ProjectID <= 0 {
		return &apperrors.IsRequired{
			Field: fieldProjectID,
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

func (reqData *SaveProjectTKTemplateWorkBalanceRequest) ToEntities(settingID int) []*tk_template_entity.TKSettingWorkBalance {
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

type GetProjectTKTemplateWorkBalanceRequest struct {
	TypeID    int
	ProjectID int
	Year      int
}

type GetProjectTKTemplateWorkBalanceResponse struct {
	TypeID int                                              `json:"tk_type_id"`
	Year   int                                              `json:"year"`
	Hours  []*GetProjectTKTemplateWorkBalanceResponse_Hours `json:"hours"`
}

type GetProjectTKTemplateWorkBalanceResponse_Hours struct {
	Month      date.Month `json:"month"`
	OverHours  *int       `json:"over_hours"`
	UnderHours *int       `json:"under_hours"`
}

func NewGetProjectTKTemplateWorkBalanceResponse(wb []*tk_template_entity.TKSettingWorkBalance, typeID, year int) *GetProjectTKTemplateWorkBalanceResponse {
	hours := make([]*GetProjectTKTemplateWorkBalanceResponse_Hours, len(wb))
	sort.Slice(wb, func(i, j int) bool {
		return wb[i].Month < wb[j].Month
	})
	for ix := range wb {
		hours[ix] = &GetProjectTKTemplateWorkBalanceResponse_Hours{
			Month:      wb[ix].Month,
			OverHours:  wb[ix].OverHours,
			UnderHours: wb[ix].UnderHours,
		}
	}

	return &GetProjectTKTemplateWorkBalanceResponse{
		TypeID: typeID,
		Year:   year,
		Hours:  hours,
	}
}
