package tk_template_usecase

import (
	"context"
	"log/slog"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_audit "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/audit"
	tk_template_model "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

const pkgName = "tk_template_usecase"

type useCase struct {
	repo    ITKTemplateRepository
	empRepo IEmployeeRepository
	trm     domain.TransactionManager
	audit   domain.Audit
	logger  domain.Logger
}

func New(
	repo ITKTemplateRepository,
	empRepo IEmployeeRepository,
	trm domain.TransactionManager,
	audit domain.Audit,
	logger domain.Logger,

) *useCase {
	return &useCase{
		repo:    repo,
		empRepo: empRepo,
		trm:     trm,
		audit:   audit,
		logger:  logger,
	}
}

func (uc *useCase) CreateTKTemplate(ctx context.Context, reqData *tk_template_model.CreateTKTemplateRequest) (int, error) {
	const fnName = "CreateTKTemplate"

	if err := reqData.Validate(); err != nil {
		return 0, err
	}

	tkType := reqData.ToTypeEntity()
	tkTemplate := reqData.ToTemplateEntity()

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		typeID, err := uc.repo.CreateTKTemplateType(ctx, tkType)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.CreateTKTemplateType", err)
		}
		tkTemplate.TKTypeID = typeID

		if err = uc.repo.SaveTKTemplate(ctx, tkTemplate); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.SaveTKTemplate", err)
		}

		return nil
	})
	if err != nil {
		return tkTemplate.TKTypeID, err
	}

	logEvent := tk_template_audit.NewCreateTKTypeAudit(tkType, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("tk_template_usecase - CreateTKTemplate - uc.audit.Create", slog.Any("err", err))
	}

	return tkTemplate.TKTypeID, nil
}

func (uc *useCase) UpdateTKTemplate(ctx context.Context, reqData *tk_template_model.UpdateTKTemplateRequest) error {
	const fnName = "UpdateTKTemplate"

	if err := reqData.Validate(); err != nil {
		return err
	}

	tkType := reqData.ToTypeEntity()

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		if err := uc.repo.UpdateTKTemplateType(ctx, tkType); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.UpdateTKTemplateType", err)
		}

		if err := uc.repo.SaveTKTemplate(ctx, reqData.ToTemplateEntity()); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.SaveTKTemplate", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	logEvent := tk_template_audit.NewUpdateTKTypeAudit(tkType, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("tk_template_usecase - UpdateTKTemplate - uc.audit.Create", slog.Any("err", err))
	}

	return nil
}

func (uc *useCase) GetTKTypeList(ctx context.Context, pagination *paginate.Pagination) ([]*tk_template_model.GetTKTypeListResponse, error) {
	const fnName = "GetTKTypeList"

	tkTypeList, err := uc.repo.GetTKTypeList(ctx, pagination)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetTKTypeList", err)
	}

	return tk_template_model.NewGetTKTypeListResponse(tkTypeList), nil
}

func (uc *useCase) SelectTypeList(ctx context.Context) ([]*domain.SelectItemDTO, error) {
	const fnName = "SelectTypeList"

	tkTypeList, err := uc.repo.SelectTKTypeList(ctx)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.SelectTKTypeList", err)
	}

	return tk_template_model.NewSelectTKTypesResponse(tkTypeList), nil
}

func (uc *useCase) GetTKTemplate(ctx context.Context, reqData *tk_template_model.GetTKTemplateRequest) (*tk_template_model.GetTKTemplateResponse, error) {
	const fnName = "Get"

	tkTemplate, err := uc.repo.GetTKTemplate(ctx, reqData.TypeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetTKTemplate", err)
	}

	return tk_template_model.NewGetTKTemplateResponse(tkTemplate), nil
}

func (uc *useCase) DeleteTKTemplate(ctx context.Context, reqData *tk_template_model.DeleteTKTemplateRequest) error {
	const fnName = "DeleteTKTemplate"

	if err := uc.repo.DeleteTKTemplateType(ctx, reqData.TKTypeID); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.DeleteTKTemplateType", err)
	}

	return nil
}

func (uc *useCase) GetWorkBalance(ctx context.Context, reqData *tk_template_model.GetTKTemplateWorkBalanceRequest) (*tk_template_model.GetTKTemplateWorkBalanceResponse, error) {
	const fnName = "GetWorkBalance"

	tkTemplate, err := uc.repo.GetTKTemplate(ctx, reqData.TKTypeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetTKTemplate", err)
	}

	workBalanceList, err := uc.repo.GetWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetWorkBalance", err)
	}

	return tk_template_model.NewGetTKTemplateWorkBalanceResponse(workBalanceList, reqData.TKTypeID, reqData.Year), nil
}
func (uc *useCase) SaveWorkBalance(ctx context.Context, reqData *tk_template_model.SaveTKTemplateWorkBalanceRequest) error {
	const fnName = "SaveWorkBalance"

	if err := reqData.Validate(); err != nil {
		return err
	}

	tkTemplate, err := uc.repo.GetTKTemplate(ctx, reqData.TKTypeID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetTKTemplate", err)
	}

	if err = uc.repo.SaveWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year, reqData.ToEntities(tkTemplate.TKSettingID)); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.SaveWorkBalance", err)
	}

	logEvent := tk_template_audit.NewUpdateTKTypeAudit(tkTemplate.TKType, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("tk_template_usecase - DeleteTKTemplate - uc.audit.Create", slog.Any("err", err))
	}

	return nil
}
