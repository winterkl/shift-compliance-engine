package tk_template_usecase

import (
	"context"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"

	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

type ITKTemplateRepository interface {
	iTKTemplateTypeRepository
	iTKTemplateRepository

	iEmployeeTKTemplateRepository

	iProjectTKTemplateRepository
}

type IEmployeeRepository interface {
	iEmployeeGetter
	iEmployeeUpdater
}

type iEmployeeGetter interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}

type iEmployeeUpdater interface {
	UpdateTKTemplateType(ctx context.Context, typeID *int, operatorID int) error
}

type iTKTemplateTypeRepository interface {
	iTKTemplateTypeGetter
	iTKTemplateTypeCreator
	iTKTemplateTypeUpdater
	iTKTemplateTypeDeleter
}

type iTKTemplateTypeGetter interface {
	GetTKTemplateType(ctx context.Context, typeID int) (*tk_template_entity.TKType, error)
}

type iTKTemplateTypeCreator interface {
	CreateTKTemplateType(ctx context.Context, tkType *tk_template_entity.TKType) (int, error)
}

type iTKTemplateTypeUpdater interface {
	UpdateTKTemplateType(ctx context.Context, tkType *tk_template_entity.TKType) error
}

type iTKTemplateTypeDeleter interface {
	DeleteTKTemplateType(ctx context.Context, typeID int) error
}

type iTKTemplateRepository interface {
	iTKTemplateSelector
	iTKTemplateGetter
	iTKTemplateUpdater
}

type iTKTemplateSelector interface {
	SelectTKTypeList(ctx context.Context) ([]*tk_template_entity.TKType, error)
}

type iTKTemplateGetter interface {
	GetTKTypeList(ctx context.Context, pagination *paginate.Pagination) ([]*tk_template_entity.TKType, error)
	GetTKTemplate(ctx context.Context, typeID int) (*tk_template_entity.TKTemplate, error)
	// GetWorkBalance Получение переработки/недоработки шаблона ТК
	GetWorkBalance(ctx context.Context, tkSettingID, year int) ([]*tk_template_entity.TKSettingWorkBalance, error)
}

type iTKTemplateUpdater interface {
	SaveTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKTemplate) error

	SaveTKSetting(ctx context.Context, tkSetting *tk_template_entity.TKSetting) (int, error)
	// SaveWorkBalance Сохранение переработки/недоработки шаблона ТК
	SaveWorkBalance(ctx context.Context, tkSettingID, year int, workBalance []*tk_template_entity.TKSettingWorkBalance) error
}

type iEmployeeTKTemplateRepository interface {
	iEmployeeTKTemplateSelector
	iEmployeeTKTemplateGetter
	iEmployeeTKTemplateUpdater
	iEmployeeTKTemplateDeleter
}

type iEmployeeTKTemplateSelector interface {
	GetSelectEmployeeTKTemplate(ctx context.Context) ([]*tk_template_entity.TKEmployeeTemplate, error)
}

type iEmployeeTKTemplateGetter interface {
	GetEmployeeTKTemplate(ctx context.Context, employeeID int) (*tk_template_entity.TKEmployeeTemplate, error)
}

type iEmployeeTKTemplateUpdater interface {
	SaveEmployeeTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKEmployeeTemplate) error
}

type iEmployeeTKTemplateDeleter interface {
	DeleteEmployeeTKTemplate(ctx context.Context, tkSettingID, employeeID int) error
}

type iProjectTKTemplateRepository interface {
	iProjectTKTemplateSelector
	iProjectTKTemplateGetter
	iProjectTKTemplateUpdater
	iProjectTKTemplateDeleter
}

type iProjectTKTemplateSelector interface {
	GetSelectProjectTKTemplate(ctx context.Context, typeID int) ([]*tk_template_entity.TKProjectTemplate, error)
}

type iProjectTKTemplateGetter interface {
	GetProjectTKTemplate(ctx context.Context, typeID, projectID int) (*tk_template_entity.TKProjectTemplate, error)
}

type iProjectTKTemplateUpdater interface {
	SaveProjectTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKProjectTemplate) error
}

type iProjectTKTemplateDeleter interface {
	DeleteProjectTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKProjectTemplate, projectID int) error
}
