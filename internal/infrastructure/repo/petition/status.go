package petition_repo

import (
	"context"

	"github.com/uptrace/bun"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

func (r *Repository) GetStatusListByIDs(ctx context.Context, ids []int) ([]*petition_entity.PetitionStatus, error) {
	var statuses []*petition_entity.PetitionStatus

	query := r.db.NewSelect().
		Model(&statuses).
		Where("id in (?)", bun.In(ids))

	err := query.Scan(ctx)

	if err != nil {
		return statuses, err
	}

	return statuses, nil
}
