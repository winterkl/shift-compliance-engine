package petition_repo

import (
	"context"

	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
)

type petitionGetter func(ctx context.Context, r *Repository, petitionID int) (petition_usecase.IPetitionPermission, error)

var petitionPermissionGetters = map[petition_entity.TypeID]petitionGetter{
	petition_entity.TypeChangeSchedule: func(ctx context.Context, r *Repository, petitionID int) (petition_usecase.IPetitionPermission, error) {
		return r.GetCorrectionSchedule(ctx, petitionID)
	},
	petition_entity.TypeSideSchedule: func(ctx context.Context, r *Repository, petitionID int) (petition_usecase.IPetitionPermission, error) {
		return r.GetCorrectionSchedule(ctx, petitionID)
	},
	petition_entity.TypeExchangeShift: func(ctx context.Context, r *Repository, petitionID int) (petition_usecase.IPetitionPermission, error) {
		return r.GetExchangeShift(ctx, petitionID)
	},
	petition_entity.TypePlannedActivity: func(ctx context.Context, r *Repository, petitionID int) (petition_usecase.IPetitionPermission, error) {
		return r.GetPlannedActivity(ctx, petitionID)
	},
}
