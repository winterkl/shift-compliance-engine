package tk_template_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
)

func (r *Repository) SaveEmployeeTKTemplate(ctx context.Context, tkTemplate *tk_template_entity.TKEmployeeTemplate) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteEmployeeTKTemplate(ctx, tx, tkTemplate.EmployeeID); err != nil {
			return fmt.Errorf("r.deleteEmployeeTKTemplate: %w", err)
		}

		if err := r.createEmployeeTKTemplate(ctx, tx, tkTemplate); err != nil {
			return fmt.Errorf("r.createEmployeeTKTemplate: %w", err)
		}

		return nil

	})
}

func (r *Repository) createEmployeeTKTemplate(ctx context.Context, tx bun.Tx, tkTemplate *tk_template_entity.TKEmployeeTemplate) error {

	if _, err := tx.NewInsert().
		Model(tkTemplate).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) deleteEmployeeTKTemplate(ctx context.Context, tx bun.Tx, employeeID int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKEmployeeTemplate)(nil)).
		Where("employee_id = ?", employeeID).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetEmployeeTKTemplate(ctx context.Context, employeeID int) (*tk_template_entity.TKEmployeeTemplate, error) {

	tk := &tk_template_entity.TKEmployeeTemplate{}

	if err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewSelect().
		Model(tk).
		Where("employee_id = ?", employeeID).
		Relation("TKSetting").
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &apperrors.TKTemplateTypeNotFound{}
		}
		return nil, err
	}

	return tk, nil
}

func (r *Repository) GetEmployeeTKTemplates(ctx context.Context, employeeIDs []int) (map[int]*tk_template_entity.TKEmployeeTemplate, error) {
	if len(employeeIDs) == 0 {
		return make(map[int]*tk_template_entity.TKEmployeeTemplate), nil
	}

	var list []*tk_template_entity.TKEmployeeTemplate
	err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewSelect().
		Model(&list).
		Where("employee_id IN (?)", bun.In(employeeIDs)).
		Relation("TKSetting").
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	res := make(map[int]*tk_template_entity.TKEmployeeTemplate, len(list))
	for _, item := range list {
		res[item.EmployeeID] = item
	}

	return res, nil
}

func (r *Repository) GetSelectEmployeeTKTemplate(ctx context.Context) ([]*tk_template_entity.TKEmployeeTemplate, error) {
	var tkList []*tk_template_entity.TKEmployeeTemplate

	if err := r.db.NewSelect().
		Model(&tkList).
		Relation("Employee", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio")
		}).
		Scan(ctx); err != nil {
		return nil, err
	}

	return tkList, nil
}

func (r *Repository) DeleteEmployeeTKTemplate(ctx context.Context, tkSettingID, employeeID int) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {
		if err := r.deleteEmployeeTKTemplate(ctx, tx, employeeID); err != nil {
			return fmt.Errorf("r.deleteEmployeeTKTemplate: %w", err)
		}

		if err := r.deleteEmployeeTKSetting(ctx, tx, tkSettingID); err != nil {
			return fmt.Errorf("r.deleteEmployeeTKSetting: %w", err)
		}

		return nil
	})
}

func (r *Repository) deleteEmployeeTKSetting(ctx context.Context, tx bun.Tx, tkSettingID int) error {

	if _, err := tx.NewDelete().
		Model((*tk_template_entity.TKSetting)(nil)).
		Where("id = ?", tkSettingID).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) Get(ctx context.Context, id int) (employee_entity.Employee, error) {
	employee := employee_entity.Employee{}
	err := r.getter.DefaultTrOrDB(ctx, r.db).NewSelect().Model(&employee).
		Relation("Post").
		Relation("Location").
		Relation("Role").
		Relation("LimitExchange").
		Where("employee.id = ?", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return employee, &apperrors.EmployeeNotFound{ID: id}
		}
		return employee, fmt.Errorf("Repository - Get - NewSelect: %w", err)
	}
	return employee, nil
}

func (r *Repository) GetByLogin(ctx context.Context, login string) (employee_entity.Employee, error) {
	var employee employee_entity.Employee
	err := r.getter.DefaultTrOrDB(ctx, r.db).NewSelect().Model(&employee).
		Relation("Post").
		Relation("Location").
		Relation("Role").
		Where("employee.login = ?", login).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return employee, &apperrors.EmployeeNotFound{Login: login}
		}
		return employee, fmt.Errorf("Repository - GetByLogin - NewSelect: %w", err)
	}
	return employee, nil
}
func (r *Repository) GetEmailList(ctx context.Context, ids []int) ([]string, error) {
	var employeeEmailList []string
	if err := r.getter.DefaultTrOrDB(ctx, r.db).NewSelect().Model((*employee_entity.Employee)(nil)).
		Column("email").
		Where("id IN (?)", bun.In(ids)).
		Scan(ctx, &employeeEmailList); err != nil {
		return employeeEmailList, err
	}
	return employeeEmailList, nil
}

type EmployeeRepository struct {
	*Repository
}

func NewEmployeeRepository(repo *Repository) *EmployeeRepository {
	return &EmployeeRepository{Repository: repo}
}

func (r *EmployeeRepository) UpdateTKTemplateType(ctx context.Context, typeID *int, operatorID int) error {
	_, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewUpdate().
		Model((*employee_entity.Employee)(nil)).
		Where("id = ?", operatorID).
		Set("tk_type_id = ?", typeID).
		Exec(ctx)
	return err
}
