package tk_template_usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	tk_template_audit "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/audit"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	tk_template_model "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *useCase) SaveEmployeeTKTemplate(ctx context.Context, reqData *tk_template_model.SaveEmployeeTKTemplateRequest) error {

	const fnName = "SaveEmployeeTKTemplate"

	if err := reqData.Validate(); err != nil {
		return err
	}

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		if err := uc.deleteEmployeeTKTemplate(ctx, reqData.EmployeeID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "uc.deleteEmployeeTKTemplate", err)
		}

		if err := uc.empRepo.UpdateTKTemplateType(ctx, reqData.TypeID, reqData.EmployeeID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "empRepo.UpdateTKTemplateType", err)
		}

		if reqData.Setting != nil {
			settingID, err := uc.repo.SaveTKSetting(ctx, reqData.Setting.ToEntity())
			if err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveTKSetting", err)
			}

			if err = uc.repo.SaveEmployeeTKTemplate(ctx, reqData.ToEntity(settingID)); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveEmployeeTKTemplate", err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	uc.createUpdateEmployeeTKTemplateAudit(ctx, reqData.TypeID, reqData.EmployeeID, reqData.User.ID)

	return nil
}

func (uc *useCase) GetEmployeeTKTemplate(ctx context.Context, reqData *tk_template_model.GetEmployeeTKTemplateRequest) (*tk_template_model.GetEmployeeTKTemplateResponse, error) {
	const fnName = "GetEmployeeTKTemplate"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	tkTemplate, err := uc.repo.GetEmployeeTKTemplate(ctx, reqData.EmployeeID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetEmployeeTKTemplate", err)
	}

	employee, err := uc.empRepo.Get(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "empRepo.Get", err)
	}

	tkType, err := uc.repo.GetTKTemplateType(ctx, reqData.TypeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetTKTemplateType", err)
	}

	var empTKType *tk_template_entity.TKType
	if employee.TKTypeID > 0 {
		empTKType, err = uc.repo.GetTKTemplateType(ctx, employee.TKTypeID)
		if err != nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetTKTemplateType", err)
		}
	}

	return tk_template_model.NewGetEmployeeTKTemplateResponse(tkTemplate, empTKType, tkType), nil
}
func (uc *useCase) GetEmployeeActualTKTemplate(ctx context.Context, reqData *tk_template_model.GetEmployeeActualTKTemplateRequest) (*tk_template_model.GetEmployeeActualTKTemplateResponse, error) {
	const fnName = "GetEmployeeActualTKTemplate"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	tkTemplate, err := uc.repo.GetEmployeeTKTemplate(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetEmployeeTKTemplate", err)
	}

	employee, err := uc.empRepo.Get(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "empRepo.Get", err)
	}

	empTKType, err := uc.repo.GetTKTemplateType(ctx, employee.TKTypeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetTKTemplateType", err)
	}

	return tk_template_model.NewGetEmployeeActualTKTemplateResponse(tkTemplate, empTKType), nil
}

func (uc *useCase) GetEmployeeWorkBalance(ctx context.Context, reqData *tk_template_model.GetEmployeeTKTemplateWorkBalanceRequest) (*tk_template_model.GetEmployeeTKTemplateWorkBalanceResponse, error) {
	const fnName = "GetEmployeeWorkBalance"

	tkTemplate, err := uc.repo.GetEmployeeTKTemplate(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetEmployeeTKTemplate", err)
	}

	workBalanceList, err := uc.repo.GetWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetWorkBalance", err)
	}

	return tk_template_model.NewGetEmployeeTKTemplateWorkBalanceResponse(workBalanceList, reqData.TypeID, reqData.Year), nil
}
func (uc *useCase) SaveEmployeeWorkBalance(ctx context.Context, reqData *tk_template_model.SaveEmployeeTKTemplateWorkBalanceRequest) error {
	const fnName = "SaveEmployeeWorkBalance"

	if err := reqData.Validate(); err != nil {
		return err
	}

	tkTemplate, err := uc.repo.GetEmployeeTKTemplate(ctx, reqData.EmployeeID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetEmployeeTKTemplate", err)
	}

	if err = uc.repo.SaveWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year, reqData.ToEntities(tkTemplate.TKSettingID)); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveWorkBalance", err)
	}

	go uc.createUpdateEmployeeTKTemplateAudit(ctx, &reqData.TypeID, reqData.EmployeeID, reqData.User.ID)

	return nil
}

func (uc *useCase) GetSelectEmployeeTKTemplate(ctx context.Context) ([]*domain.SelectItemDTO, error) {
	const fnName = "GetSelectEmployeeTKTemplate"

	tkList, err := uc.repo.GetSelectEmployeeTKTemplate(ctx)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetSelectEmployeeTKTemplate", err)
	}

	return tk_template_model.NewGetSelectEmployeeTKTemplate(tkList), nil
}

func (uc *useCase) deleteEmployeeTKTemplate(ctx context.Context, employeeID int) error {

	const fnName = "deleteEmployeeTKTemplate"

	tkEmp, err := uc.repo.GetEmployeeTKTemplate(ctx, employeeID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetEmployeeTKTemplate", err)
	}

	if tkEmp != nil {
		if err = uc.repo.DeleteEmployeeTKTemplate(ctx, tkEmp.TKSettingID, tkEmp.EmployeeID); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "repo.DeleteEmployeeTKTemplate", err)
		}
	}

	return nil
}

func (uc *useCase) createUpdateEmployeeTKTemplateAudit(ctx context.Context, typeID *int, employeeID, userID int) {
	const fnName = "createUpdateEmployeeTKTemplateAudit"

	if typeID == nil {
		return
	}

	tkType, err := uc.repo.GetTKTemplateType(ctx, *typeID)
	if err != nil {
		message := fmt.Sprintf("%v --> %v --> repo.GetTKTemplateType", pkgName, fnName)
		uc.logger.Warning(message, slog.Any("err", err))
		return
	}

	logEvent := tk_template_audit.NewUpdateEmployeeTKTemplateAudit(tkType, userID, employeeID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		message := fmt.Sprintf("%v --> %v --> audit.Create", pkgName, fnName)
		uc.logger.Warning(message, slog.Any("err", err))
	}
}
