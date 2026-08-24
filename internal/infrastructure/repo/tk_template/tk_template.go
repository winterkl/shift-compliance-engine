package tk_template_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

type Repository struct {
	db     *postgres.Postgres
	getter *trmbun.CtxGetter
}

func New(db *postgres.Postgres, getter *trmbun.CtxGetter) *Repository {
	return &Repository{
		db:     db,
		getter: getter,
	}
}

func (r *Repository) GetTKTemplateType(ctx context.Context, typeID int) (*tk_template_entity.TKType, error) {

	tk := &tk_template_entity.TKType{}

	if err := r.db.NewSelect().
		Model(tk).
		Where("id = ?", typeID).
		Scan(ctx); err != nil {
		return tk, err
	}

	return tk, nil
}

func (r *Repository) CreateTKTemplateType(ctx context.Context, tkType *tk_template_entity.TKType) (int, error) {

	if _, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(tkType).
		Exec(ctx); err != nil {
		if pgError, ok := err.(*pgconn.PgError); ok {
			if pgError.Code == r.db.Errors.CodeUniqueConstraint {
				return 0, &apperrors.TKTemplateTypeAlreadyExists{Title: tkType.Title}
			}
		}
		return 0, err
	}

	return tkType.ID, nil
}

func (r *Repository) UpdateTKTemplateType(ctx context.Context, tkType *tk_template_entity.TKType) error {

	if _, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewUpdate().
		Model(tkType).
		Where("id = ?", tkType.ID).
		Set("title = ?", tkType.Title).
		Exec(ctx); err != nil {
		if pgError, ok := err.(*pgconn.PgError); ok {
			if pgError.Code == r.db.Errors.CodeUniqueConstraint {
				return &apperrors.TKTemplateTypeAlreadyExists{Title: tkType.Title}
			}
		}
		return err
	}

	return nil
}

func (r *Repository) DeleteTKTemplateType(ctx context.Context, typeID int) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		tkTemplate, err := r.GetTKTemplate(ctx, typeID)
		if err != nil {
			return fmt.Errorf("r.GetTKTemplate: %w", err)
		}

		if err = r.deleteTKTemplate(ctx, tx, tkTemplate.ID); err != nil {
			return fmt.Errorf("r.deleteTKTemplate: %w", err)
		}

		if err = r.deleteSetting(ctx, tx, tkTemplate.TKSettingID); err != nil {
			return fmt.Errorf("r.deleteSetting: %w", err)
		}

		if _, err = tx.NewDelete().
			Model((*tk_template_entity.TKType)(nil)).
			Where("id = ?", typeID).
			Exec(ctx); err != nil {
			if pgError, ok := err.(*pgconn.PgError); ok {
				if pgError.Code == r.db.Errors.CodeConstraint {
					return &apperrors.ObjectAlreadyInUse{
						Name: "Шаблон",
					}
				}
			}
			return err
		}

		return nil

	})
}

func (r *Repository) SaveTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKTemplate) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		oldTKTemplate, err := r.GetTKTemplate(ctx, tkTemplate.TKTypeID)
		if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
			return fmt.Errorf("r.GetTKTemplate: %w", err)
		}

		if oldTKTemplate != nil {
			if err = r.deleteTKTemplate(ctx, tx, oldTKTemplate.ID); err != nil {
				return fmt.Errorf("r.deleteTKTemplate: %w", err)
			}

			if err = r.deleteSetting(ctx, tx, oldTKTemplate.TKSettingID); err != nil {
				return fmt.Errorf("r.deleteSetting: %w", err)
			}
		}

		if err = r.createSetting(ctx, tx, tkTemplate.TKSetting); err != nil {
			return fmt.Errorf("r.createSetting: %w", err)
		}

		tkTemplate.TKSettingID = tkTemplate.TKSetting.ID

		if err = r.createTKTemplate(ctx, tx, tkTemplate); err != nil {
			return fmt.Errorf("r.createSetting: %w", err)
		}

		return nil
	})
}

func (r *Repository) createTKTemplate(ctx context.Context, tx bun.Tx, tkTemplate *tk_template_entity.TKTemplate) error {

	if _, err := tx.NewInsert().
		Model(tkTemplate).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) deleteTKTemplate(ctx context.Context, tx bun.Tx, id int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKTemplate)(nil)).
		Where("id = ?", id).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) SaveTKSetting(ctx context.Context, tkSetting *tk_template_entity.TKSetting) (int, error) {

	return tkSetting.ID, r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteSetting(ctx, tx, tkSetting.ID); err != nil {
			return fmt.Errorf("r.deleteSetting: %w", err)
		}

		if err := r.createSetting(ctx, tx, tkSetting); err != nil {
			return fmt.Errorf("r.createSetting: %w", err)
		}

		return nil

	})
}

func (r *Repository) createSetting(ctx context.Context, tx bun.Tx, tkSetting *tk_template_entity.TKSetting) error {

	if _, err := tx.NewInsert().
		Model(tkSetting).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) deleteSetting(ctx context.Context, tx bun.Tx, tkSettingID int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKSetting)(nil)).
		Where("id = ?", tkSettingID).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetTKTemplate(ctx context.Context, typeID int) (*tk_template_entity.TKTemplate, error) {
	tk := &tk_template_entity.TKTemplate{}

	if err := r.db.NewSelect().
		Model(tk).
		Where("tk_type_id = ?", typeID).
		Relation("TKType").
		Relation("TKSetting").
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &apperrors.TKTemplateTypeNotFound{}
		}
		return tk, err
	}

	return tk, nil
}

func (r *Repository) SelectTKTypeList(ctx context.Context) ([]*tk_template_entity.TKType, error) {
	var list []*tk_template_entity.TKType

	if err := r.db.NewSelect().
		Model(&list).
		Scan(ctx); err != nil {
		return list, err
	}

	return list, nil
}

func (r *Repository) GetTKTypeList(ctx context.Context, pagination *paginate.Pagination) ([]*tk_template_entity.TKType, error) {
	var list []*tk_template_entity.TKType

	query := r.db.NewSelect().
		Model(&list).
		Order("title")

	// Если нужна пагинация
	if pagination != nil {
		if err := pagination.CalculatePagesCount(ctx, query); err != nil {
			return nil, err
		}
		if pagination.PageCounter < pagination.CurrentPage {
			return list, nil
		}
		query = pagination.AddPagination(query)
	}

	if err := query.Scan(ctx); err != nil {
		return list, err
	}

	return list, nil
}

func (r *Repository) SaveWorkBalance(ctx context.Context, tkSettingID, year int, workBalance []*tk_template_entity.TKSettingWorkBalance) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteWorkBalance(ctx, tx, tkSettingID, year); err != nil {
			return fmt.Errorf("r.deleteWorkBalance: %w", err)
		}

		if err := r.createWorkBalance(ctx, tx, workBalance); err != nil {
			return fmt.Errorf("r.createWorkBalance: %w", err)
		}

		return nil

	})
}

func (r *Repository) createWorkBalance(ctx context.Context, tx bun.Tx, workBalance []*tk_template_entity.TKSettingWorkBalance) error {
	if _, err := tx.NewInsert().
		Model(&workBalance).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) deleteWorkBalance(ctx context.Context, tx bun.Tx, tkSettingID, year int) error {
	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKSettingWorkBalance)(nil)).
		Where("tk_setting_id = ?", tkSettingID).
		Where("year = ?", year).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetWorkBalance(ctx context.Context, tkSettingID, year int) ([]*tk_template_entity.TKSettingWorkBalance, error) {
	var list []*tk_template_entity.TKSettingWorkBalance

	if err := r.db.NewSelect().
		Model(&list).
		Where("tk_setting_id = ?", tkSettingID).
		Where("year = ?", year).
		Scan(ctx); err != nil {
		return list, err
	}

	return list, nil
}
