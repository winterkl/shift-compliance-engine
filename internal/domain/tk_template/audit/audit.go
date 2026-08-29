package audit

import (
	"fmt"
	"github.com/winterkl/shift-compliance-engine/internal/domain"

	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
)

func NewCreateTKTypeAudit(tkType *tk_template_entity.TKType, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionCreateTKType,
		PerformerID: performerID,
		Description: fmt.Sprintf("Добавление шаблона %s", tkType.Title),
	}
}

func NewUpdateTKTypeAudit(tkType *tk_template_entity.TKType, performerID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionUpdateTKType,
		PerformerID: performerID,
		Description: fmt.Sprintf("Изменение шаблона %s", tkType.Title),
	}
}

func NewUpdateEmployeeTKTemplateAudit(tkType *tk_template_entity.TKType, performerID, employeeID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionUpdateEmployeeTKTemplate,
		PerformerID: performerID,
		EmployeeID:  employeeID,
		Description: fmt.Sprintf("Изменение индивидуального шаблона %s", tkType.Title),
	}
}

func NewUpdateProjectTKTemplateAudit(tkType *tk_template_entity.TKType, performerID, projectID int) *domain.LogEvent {
	return &domain.LogEvent{
		ActionID:    domain.ActionUpdateProjectTKTemplate,
		PerformerID: performerID,
		ProjectID:   projectID,
		Description: fmt.Sprintf("Изменение индивидуального шаблона %s", tkType.Title),
	}
}
