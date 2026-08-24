package schedule_repo

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
)

type ShiftRepository struct {
	db           *postgres.Postgres
	getter       *trmbun.CtxGetter
	shiftDayRepo *ShiftDayRepository
}

func NewShiftRepository(db *postgres.Postgres, getter *trmbun.CtxGetter, shiftDayRepo *ShiftDayRepository) *ShiftRepository {
	return &ShiftRepository{
		db:           db,
		getter:       getter,
		shiftDayRepo: shiftDayRepo,
	}
}

func (r *ShiftRepository) Store(ctx context.Context, shift schedule_entity.ScheduleShift) (schedule_entity.ScheduleShift, error) {

	return shift, r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		if shift.ID == 0 {
			err := r.insertScheduleShift(ctx, tx, &shift)
			if err != nil {
				return fmt.Errorf("ShiftRepository - Store - NewInsert: %w", err)
			}
		} else {
			err := r.updateScheduleShift(ctx, tx, &shift)
			if err != nil {
				return fmt.Errorf("ShiftRepository - Store - NewUpdate: %w", err)
			}
		}

		for _, day := range shift.Days {
			day.ShiftID = shift.ID
			err := r.shiftDayRepo.Store(ctx, *day)
			if err != nil {
				return fmt.Errorf("ShiftRepository - Store - r.shiftDayRepo.Store: %w", err)
			}
		}

		return nil
	})
}

func (r *ShiftRepository) StorePetitionV2(ctx context.Context, shift *schedule_entity.ScheduleShift) (*schedule_entity.ScheduleShift, error) {

	return shift, r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		if shift.ID == 0 {
			err := r.insertScheduleShift(ctx, tx, shift)
			if err != nil {
				return fmt.Errorf("insertScheduleShift %w", err)
			}
		} else {
			err := r.updateScheduleShift(ctx, tx, shift)
			if err != nil {
				return fmt.Errorf("updateScheduleShift %w", err)
			}
		}

		for _, day := range shift.Days {
			day.ShiftID = shift.ID
			err := r.shiftDayRepo.Store(ctx, *day)
			if err != nil {
				return fmt.Errorf("shiftDayRepo.Store: %w", err)
			}
		}

		return nil
	})
}

func (r *ShiftRepository) FindByID(ctx context.Context, id int) (*schedule_entity.ScheduleShift, error) {
	shift := &schedule_entity.ScheduleShift{}

	if err := r.db.NewSelect().
		Model(shift).
		Relation("Days.DayType").
		Relation("Days.WorkShifts.Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Where("id = ?", id).
		Scan(ctx); err != nil {
		return shift, err
	}

	return shift, nil
}

func (r *ShiftRepository) insertScheduleShift(ctx context.Context, tx bun.Tx, shift *schedule_entity.ScheduleShift) error {
	_, err := tx.NewInsert().Model(shift).Exec(ctx)
	return err
}

func (r *ShiftRepository) updateScheduleShift(ctx context.Context, tx bun.Tx, shift *schedule_entity.ScheduleShift) error {
	_, err := tx.NewUpdate().Model(shift).WherePK().Exec(ctx)
	return err
}
