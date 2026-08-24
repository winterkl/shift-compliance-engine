package petition_repo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
)

func (r *Repository) CreateComment(ctx context.Context, comment *petition_entity.PetitionComment) error {

	_, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(comment).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) CreateCommentList(ctx context.Context, comment []*petition_entity.PetitionComment) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewMerge().
		Model(new(petition_entity.PetitionComment)).
		With("_data", r.db.NewValues(&comment)).
		Using("_data").
		On("petition_comment.id = _data.id").
		WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
			return q.
				Value("petition_id", "_data.petition_id").
				Value("author_id", "_data.author_id").
				Value("created_at", "_data.created_at").
				Value("content", "_data.content").
				Value("updated_at", "_data.updated_at").
				Value("status", "_data.status")
		}).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetActiveList(ctx context.Context, petitionID int) ([]*petition_entity.PetitionComment, error) {
	var comments []*petition_entity.PetitionComment

	query := r.db.NewSelect().
		Model(&comments).
		Relation("Author.Role").
		Relation("Petition").
		Where("petition_id = ?", petitionID).
		OrderExpr("petition_comment.id desc")

	err := query.Scan(ctx)

	if err != nil {
		return comments, err
	}

	return comments, nil
}

func (r *Repository) GetComment(ctx context.Context, id int) (*petition_entity.PetitionComment, error) {
	comment := &petition_entity.PetitionComment{}

	query := r.db.NewSelect().
		Model(comment).
		Relation("Author").
		Relation("Petition").
		Where("petition_comment.id = ?", id)

	err := query.Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return comment, &apperrors.PetitionCommentNotFound{ID: id}
		}
		return comment, err
	}

	return comment, nil
}

func (r *Repository) UpdateComment(ctx context.Context, comment *petition_entity.PetitionComment) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewUpdate().
		Model(comment).
		Where("id = ?", comment.ID).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) DeleteComment(ctx context.Context, commentID int) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewDelete().
		Model((*petition_entity.PetitionComment)(nil)).
		Where("id = ?", commentID).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}
