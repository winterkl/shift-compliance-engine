package petition_models

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

func NewSelectStatusList(statuses []*petition_entity.PetitionStatus) []*domain.SelectItemDTO {
	result := make([]*domain.SelectItemDTO, len(statuses))
	for ix := range statuses {
		result[ix] = &domain.SelectItemDTO{
			ID:    statuses[ix].ID,
			Title: statuses[ix].Title,
		}
	}

	return result
}
