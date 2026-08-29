package tk_template_router

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	"github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

type ITKTemplateUC interface {
	iTKTemplate

	iEmployeeTKTemplate

	iProjectTKTemplate
}

type iTKTemplate interface {
	iTKTemplateSelector
	iTKTemplateGetter
	iTKTemplateCreator
	iTKTemplateUpdater
	iTKTemplateDeleter
}

type iTKTemplateSelector interface {
	SelectTypeList(ctx context.Context) ([]*domain.SelectItemDTO, error)
}

type iTKTemplateGetter interface {
	GetTKTemplate(ctx context.Context, reqData *tk_template_dto.GetTKTemplateRequest) (*tk_template_dto.GetTKTemplateResponse, error)
	GetTKTypeList(ctx context.Context, pagination *paginate.Pagination) ([]*tk_template_dto.GetTKTypeListResponse, error)
	// GetWorkBalance Метод получения переработки/недоработки
	GetWorkBalance(ctx context.Context, reqData *tk_template_dto.GetTKTemplateWorkBalanceRequest) (*tk_template_dto.GetTKTemplateWorkBalanceResponse, error)
}

type iTKTemplateCreator interface {
	CreateTKTemplate(ctx context.Context, reqData *tk_template_dto.CreateTKTemplateRequest) (int, error)
	// SaveWorkBalance Метод сохранения переработок/недоработок
	SaveWorkBalance(ctx context.Context, reqData *tk_template_dto.SaveTKTemplateWorkBalanceRequest) error
}

type iTKTemplateUpdater interface {
	UpdateTKTemplate(ctx context.Context, reqData *tk_template_dto.UpdateTKTemplateRequest) error
}

type iTKTemplateDeleter interface {
	DeleteTKTemplate(ctx context.Context, reqData *tk_template_dto.DeleteTKTemplateRequest) error
}

type iEmployeeTKTemplate interface {
	iEmployeeTKTemplateSelector
	iEmployeeTKTemplateGetter
	iEmployeeTKTemplateUpdater
}

type iEmployeeTKTemplateSelector interface {
	GetSelectEmployeeTKTemplate(ctx context.Context) ([]*domain.SelectItemDTO, error)
}

type iEmployeeTKTemplateGetter interface {
	GetEmployeeTKTemplate(ctx context.Context, reqData *tk_template_dto.GetEmployeeTKTemplateRequest) (*tk_template_dto.GetEmployeeTKTemplateResponse, error)
	// GetEmployeeActualTKTemplate Метод получения заданного у оператора индивидуального шаблона
	GetEmployeeActualTKTemplate(ctx context.Context, reqData *tk_template_dto.GetEmployeeActualTKTemplateRequest) (*tk_template_dto.GetEmployeeActualTKTemplateResponse, error)
	// GetEmployeeWorkBalance Метод получения переработки/недоработки
	GetEmployeeWorkBalance(ctx context.Context, reqData *tk_template_dto.GetEmployeeTKTemplateWorkBalanceRequest) (*tk_template_dto.GetEmployeeTKTemplateWorkBalanceResponse, error)
}

type iEmployeeTKTemplateUpdater interface {
	SaveEmployeeTKTemplate(ctx context.Context, reqData *tk_template_dto.SaveEmployeeTKTemplateRequest) error
	// SaveEmployeeWorkBalance Метод сохранения переработок/недоработок
	SaveEmployeeWorkBalance(ctx context.Context, reqData *tk_template_dto.SaveEmployeeTKTemplateWorkBalanceRequest) error
}

type iProjectTKTemplate interface {
	iProjectTKTemplateSelector
	iProjectTKTemplateGetter
	iProjectTKTemplateUpdater
}

type iProjectTKTemplateSelector interface {
	GetSelectProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.GetSelectProjectTKTemplate) ([]*domain.SelectItemDTO, error)
}

type iProjectTKTemplateGetter interface {
	GetProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.GetProjectTKTemplateRequest) (*tk_template_dto.GetProjectTKTemplateResponse, error)
	// GetProjectWorkBalance Метод получения переработки/недоработки
	GetProjectWorkBalance(ctx context.Context, reqData *tk_template_dto.GetProjectTKTemplateWorkBalanceRequest) (*tk_template_dto.GetProjectTKTemplateWorkBalanceResponse, error)
}

type iProjectTKTemplateUpdater interface {
	SaveProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.SaveProjectTKTemplateRequest) error
	// SaveProjectWorkBalance Метод сохранения переработки/недоработки
	SaveProjectWorkBalance(ctx context.Context, reqData *tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest) error
}
