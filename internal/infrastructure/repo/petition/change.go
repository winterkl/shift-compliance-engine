package petition_repo

import (
	"context"

	"github.com/uptrace/bun"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

func (r *Repository) CreateChange(ctx context.Context, change *petition_entity.PetitionChange) error {

	_, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(change).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) CreateChangeList(ctx context.Context, changeList []*petition_entity.PetitionChange) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewMerge().
		Model(new(petition_entity.PetitionChange)).
		With("_data", r.db.NewValues(&changeList)).
		Using("_data").
		On("petition_change.id = _data.id").
		WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
			return q.
				Value("petition_id", "_data.petition_id").
				Value("employee_id", "_data.employee_id").
				Value("created_at", "_data.created_at").
				Value("property_id", "_data.property_id").
				Value("value_from", "_data.value_from").
				Value("value_to", "_data.value_to")
		}).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}
