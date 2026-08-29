package tk_template_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
)

type TKType struct {
	ID    int `bun:"id,pk,autoincrement"`
	Title string
}

type TKTemplate struct {
	ID          int `bun:"id,pk,autoincrement"`
	TKTypeID    int
	TKType      *TKType `bun:"rel:belongs-to,join:tk_type_id=id"`
	TKSettingID int
	TKSetting   *TKSetting `bun:"rel:belongs-to,join:tk_setting_id=id"`
}

func (tkt *TKTemplate) CopySetting() *TKSetting {
	setting := &TKSetting{
		ShiftDuration:          tkt.TKSetting.ShiftDuration,
		IsCancelShiftDuration:  tkt.TKSetting.IsCancelShiftDuration,
		InterShiftRest:         tkt.TKSetting.InterShiftRest,
		IsCancelInterShiftRest: tkt.TKSetting.IsCancelInterShiftRest,
		HoursPerWeek:           tkt.TKSetting.HoursPerWeek,
		ContinuousRest:         tkt.TKSetting.ContinuousRest,
	}
	return setting
}

type TKSetting struct {
	ID                     int `bun:"id,pk,autoincrement"`
	ShiftDuration          *int
	IsCancelShiftDuration  bool
	InterShiftRest         *int
	IsCancelInterShiftRest bool
	HoursPerWeek           *int
	ContinuousRest         *int
	WorkBalance            []*TKSettingWorkBalance `bun:"rel:has-many,join:id=tk_setting_id"`
}

type TKSettingWorkBalance struct {
	TKSettingID int
	TKSetting   *TKSetting `bun:"rel:belongs-to,join:tk_setting_id=id"`
	Year        int
	Month       int
	OverHours   *int `bun:",nullzero"`
	UnderHours  *int `bun:",nullzero"`
}

type TKEmployeeTemplate struct {
	EmployeeID  int
	Employee    *employee_entity.Employee `bun:"rel:belongs-to,join:employee_id=id"`
	TKSettingID int
	TKSetting   *TKSetting `bun:"rel:belongs-to,join:tk_setting_id=id"`
}

func (tke *TKEmployeeTemplate) ConvertToTKTemplate(tkType *TKType) *TKTemplate {
	return &TKTemplate{
		TKTypeID:    tkType.ID,
		TKType:      tkType,
		TKSettingID: tke.TKSettingID,
		TKSetting:   tke.TKSetting,
	}
}

type TKProjectTemplate struct {
	ProjectID   int
	Project     *project_entity.Project `bun:"rel:belongs-to,join:project_id=id"`
	TKTypeID    int
	TKType      *TKType `bun:"rel:belongs-to,join:tk_type_id=id"`
	TKSettingID int
	TKSetting   *TKSetting `bun:"rel:belongs-to,join:tk_setting_id=id"`
}

func (tke *TKProjectTemplate) ConvertToTKTemplate() *TKTemplate {
	return &TKTemplate{
		TKTypeID:    tke.TKTypeID,
		TKType:      tke.TKType,
		TKSettingID: tke.TKSettingID,
		TKSetting:   tke.TKSetting,
	}
}
