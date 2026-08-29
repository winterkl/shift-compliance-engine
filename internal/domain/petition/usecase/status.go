package petition_usecase

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) SelectCorrectionStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error) {

	const fnName = "SelectCorrectionStatusList"

	statuses, err := uc.petitionRepo.GetStatusListByIDs(ctx, petition_entity.CorrectionStatuses)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetStatusListByIDs", err)
	}

	return petition_models.NewSelectStatusList(statuses), nil
}

func (uc *UseCase) SelectExchangeStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error) {

	const fnName = "SelectExchangeStatusList"

	statuses, err := uc.petitionRepo.GetStatusListByIDs(ctx, petition_entity.ExchangeStatuses)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetStatusListByIDs", err)
	}

	return petition_models.NewSelectStatusList(statuses), nil
}

func (uc *UseCase) SelectPlannedStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error) {

	const fnName = "SelectPlannedStatusList"

	statuses, err := uc.petitionRepo.GetStatusListByIDs(ctx, petition_entity.PlannedStatuses)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetStatusListByIDs", err)
	}

	return petition_models.NewSelectStatusList(statuses), nil
}
