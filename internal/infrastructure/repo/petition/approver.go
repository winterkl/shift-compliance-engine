package petition_repo

import (
	"context"

	"github.com/uptrace/bun"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_repo_models "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/petition/models"
)

func (r *Repository) UpsertApprovers(ctx context.Context, petition *petition_entity.Petition) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewMerge().
		Model(new(petition_repo_models.PetitionApprover)).
		With("_data", r.db.NewValues(new(petition_repo_models.NewPetitionApproverList(petition.ID, petition.Approvers)))).
		Using("_data").
		On("petition_approver.petition_id = _data.petition_id AND petition_approver.employee_id = _data.employee_id").
		WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
			return q.
				Value("petition_id", "_data.petition_id").
				Value("employee_id", "_data.employee_id")
		}).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}
