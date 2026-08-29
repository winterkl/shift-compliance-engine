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
	tk_template_dto "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *useCase) SaveProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.SaveProjectTKTemplateRequest) error {

	const fnName = "SetProjectTKTemplate"

	if err := reqData.Validate(); err != nil {
		return err
	}

	if !reqData.IsIndividual {
		tkTemplate, err := uc.repo.GetProjectTKTemplate(ctx, reqData.TypeID, reqData.ProjectID)
		if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
			return error_utils.NewWrapLogError(pkgName, fnName, "repo.GetProjectTKTemplate", err)
		}

		if tkTemplate != nil {
			if err = uc.repo.DeleteProjectTKTemplate(ctx, tkTemplate, reqData.ProjectID); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "repo.DeleteTKTemplate", err)
			}
		}

		return nil
	}

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		settingID, err := uc.repo.SaveTKSetting(ctx, reqData.Setting.ToEntity())
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveTKSetting", err)
		}

		if err = uc.repo.SaveProjectTKTemplate(ctx, reqData.ToEntity(settingID)); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveProjectTKTemplate", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	uc.createUpdateProjectTKTemplateAudit(ctx, reqData.TypeID, reqData.ProjectID, reqData.User.ID)

	return nil
}

func (uc *useCase) GetProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.GetProjectTKTemplateRequest) (*tk_template_dto.GetProjectTKTemplateResponse, error) {
	const fnName = "GetProjectTKTemplate"

	tkTemplate, err := uc.repo.GetProjectTKTemplate(ctx, reqData.TypeID, reqData.ProjectID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetProjectTKTemplate", err)
	}

	var tkType *tk_template_entity.TKType
	if tkTemplate != nil {
		tkType = tkTemplate.TKType
	}

	if tkTemplate == nil {
		tkType, err = uc.repo.GetTKTemplateType(ctx, reqData.TypeID)
		if err != nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetTKTemplateType", err)
		}
	}

	return tk_template_dto.NewGetProjectTKTemplateResponse(tkTemplate, tkType), nil
}

func (uc *useCase) GetSelectProjectTKTemplate(ctx context.Context, reqData *tk_template_dto.GetSelectProjectTKTemplate) ([]*domain.SelectItemDTO, error) {
	const fnName = "GetSelectProjectTKTemplate"

	tkList, err := uc.repo.GetSelectProjectTKTemplate(ctx, reqData.TypeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetSelectProjectTKTemplate", err)
	}

	return tk_template_dto.NewGetSelectProjectTKTemplate(tkList), nil
}

func (uc *useCase) GetProjectWorkBalance(ctx context.Context, reqData *tk_template_dto.GetProjectTKTemplateWorkBalanceRequest) (*tk_template_dto.GetProjectTKTemplateWorkBalanceResponse, error) {
	const fnName = "GetProjectWorkBalance"

	tkTemplate, err := uc.repo.GetProjectTKTemplate(ctx, reqData.TypeID, reqData.ProjectID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetProjectTKTemplate", err)
	}

	workBalanceList, err := uc.repo.GetWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetWorkBalance", err)
	}

	return tk_template_dto.NewGetProjectTKTemplateWorkBalanceResponse(workBalanceList, reqData.TypeID, reqData.Year), nil
}
func (uc *useCase) SaveProjectWorkBalance(ctx context.Context, reqData *tk_template_dto.SaveProjectTKTemplateWorkBalanceRequest) error {
	const fnName = "SaveProjectWorkBalance"

	if err := reqData.Validate(); err != nil {
		return err
	}

	tkTemplate, err := uc.repo.GetProjectTKTemplate(ctx, reqData.TypeID, reqData.ProjectID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.repo.GetProjectTKTemplate", err)
	}

	if err = uc.repo.SaveWorkBalance(ctx, tkTemplate.TKSettingID, reqData.Year, reqData.ToEntities(tkTemplate.TKSettingID)); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "repo.SaveWorkBalance", err)
	}

	uc.createUpdateProjectTKTemplateAudit(ctx, reqData.TypeID, reqData.ProjectID, reqData.User.ID)

	return nil
}

func (uc *useCase) createUpdateProjectTKTemplateAudit(ctx context.Context, typeID, projectID, userID int) {
	const fnName = "createUpdateProjectTKTemplateAudit"

	tkType, err := uc.repo.GetTKTemplateType(ctx, typeID)
	if err != nil {
		message := fmt.Sprintf("%v --> %v --> repo.GetTKTemplateType", pkgName, fnName)
		uc.logger.Warning(message, slog.Any("err", err))
		return
	}

	logEvent := tk_template_audit.NewUpdateProjectTKTemplateAudit(tkType, userID, projectID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		message := fmt.Sprintf("%v --> %v --> audit.Create", pkgName, fnName)
		uc.logger.Warning(message, slog.Any("err", err))
	}
}
