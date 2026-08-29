package models

import (
	"context"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"

	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
)

type IContextResolver interface {
	// Resolve собирает все данные, необходимые правилам.
	Resolve(ctx context.Context, req *CheckRequest) (*EvaluationContext, error)
}

type IRule interface {
	// Check возвращает все найденные нарушения по конкретному правилу.
	Check(evalCtx *EvaluationContext) ([]*Violation, error)
}

type EvaluationContext struct {
	Request        *CheckRequest
	Operator       *employee_entity.Employee
	TKTypeID       int
	TargetMode     bool
	SkipCheck      bool
	ProductionRate float64

	EffectiveSetting   *tk_template_entity.TKSetting
	MonthBalanceLimits map[string]*tk_template_entity.TKSettingWorkBalance

	Shifts   []*WorkShift
	Calendar *CalendarContext
}

//go:generate mockgen -destination=mocks/tk_template_mock.go -package=tk_template_mocks github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models ITKTemplateRepository,IEmployeeRepository

type ITKTemplateRepository interface {
	iTKTemplate
	iEmployeeTKTemplate
	iProjectTKTemplate
}

type iTKTemplate interface {
	iTKTemplateGetter
}

type iTKTemplateGetter interface {
	GetTKTemplate(ctx context.Context, typeID int) (*tk_template_entity.TKTemplate, error)
	GetWorkBalance(ctx context.Context, tkSettingID, year int) ([]*tk_template_entity.TKSettingWorkBalance, error)
}

type iEmployeeTKTemplate interface {
	iEmployeeTKTemplateGetter
}

type iEmployeeTKTemplateGetter interface {
	GetEmployeeTKTemplate(ctx context.Context, employeeID int) (*tk_template_entity.TKEmployeeTemplate, error)
	GetEmployeeTKTemplates(ctx context.Context, employeeIDs []int) (map[int]*tk_template_entity.TKEmployeeTemplate, error)
}

type iProjectTKTemplate interface {
	iProjectTKTemplateGetter
}

type iProjectTKTemplateGetter interface {
	GetProjectTKTemplate(ctx context.Context, typeID, projectID int) (*tk_template_entity.TKProjectTemplate, error)
}

type IEmployeeRepository interface {
	iEmployeeGetter
}

type iEmployeeGetter interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}
