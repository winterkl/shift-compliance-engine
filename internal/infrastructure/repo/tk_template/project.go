package tk_template_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
)

func (r *Repository) SaveProjectTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKProjectTemplate) error {

	return r.getter.InNestedTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteProjectTKTemplate(ctx, tx, tkTemplate.TKTypeID, tkTemplate.ProjectID); err != nil {
			return fmt.Errorf("r.deleteProjectTKTemplate: %w", err)
		}

		if err := r.createProjectTKTemplate(ctx, tx, tkTemplate); err != nil {
			return fmt.Errorf("r.createProjectTKTemplate: %w", err)
		}

		return nil

	})
}

func (r *Repository) createProjectTKTemplate(ctx context.Context, tx bun.Tx, tkTemplate *tk_template_entity.TKProjectTemplate) error {

	if _, err := tx.NewInsert().
		Model(tkTemplate).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) deleteProjectTKTemplate(ctx context.Context, tx bun.Tx, typeID, projectID int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKProjectTemplate)(nil)).
		Where("tk_type_id = ?", typeID).
		Where("project_id = ?", projectID).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetProjectTKTemplate(ctx context.Context, typeID, projectID int) (*tk_template_entity.TKProjectTemplate, error) {
	tk := &tk_template_entity.TKProjectTemplate{}

	if err := r.db.NewSelect().
		Model(tk).
		Where("tk_type_id = ?", typeID).
		Where("project_id = ?", projectID).
		Relation("TKType").
		Relation("TKSetting").
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &apperrors.TKTemplateTypeNotFound{}
		}
		return nil, err
	}

	return tk, nil
}

func (r *Repository) GetProjectTKTemplateList(ctx context.Context, projectID int) ([]*tk_template_entity.TKProjectTemplate, error) {
	var list []*tk_template_entity.TKProjectTemplate

	if err := r.db.NewSelect().
		Model(&list).
		Where("project_id = ?", projectID).
		Relation("TKType").
		Relation("TKSetting").
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &apperrors.TKTemplateTypeNotFound{}
		}
		return nil, err
	}

	return list, nil
}

func (r *Repository) GetSelectProjectTKTemplate(ctx context.Context, typeID int) ([]*tk_template_entity.TKProjectTemplate, error) {
	var tkList []*tk_template_entity.TKProjectTemplate

	if err := r.db.NewSelect().
		Model(&tkList).
		Where("tk_type_id = ?", typeID).
		Relation("Project", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Scan(ctx); err != nil {
		return nil, err
	}

	return tkList, nil
}

func (r *Repository) DeleteProjectTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKProjectTemplate, projectID int) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteProjectTKTemplate(ctx, tx, tkTemplate.TKTypeID, projectID); err != nil {
			return fmt.Errorf("r.deleteProjectTKTemplate: %w", err)
		}

		if err := r.deleteProjectTKSetting(ctx, tx, tkTemplate.TKSettingID); err != nil {
			return fmt.Errorf("r.deleteProjectTKSetting: %w", err)
		}

		return nil

	})
}

func (r *Repository) deleteProjectTKSetting(ctx context.Context, tx bun.Tx, tkSettingID int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKSetting)(nil)).
		Where("id = ?", tkSettingID).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}
