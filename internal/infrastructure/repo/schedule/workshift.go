package schedule_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
)

type WorkShiftRepository struct {
	db     *postgres.Postgres
	getter *trmbun.CtxGetter
}

func NewWorkShiftRepository(db *postgres.Postgres, getter *trmbun.CtxGetter) *WorkShiftRepository {
	return &WorkShiftRepository{
		db:     db,
		getter: getter,
	}
}

func (r *WorkShiftRepository) Get(ctx context.Context, id int) (schedule_entity.ScheduleWorkShift, error) {
	ws := schedule_entity.ScheduleWorkShift{}
	err := r.db.NewSelect().Model(&ws).
		Relation("Day.Shift").
		Relation("Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Relation("Events.EventType").
		Where("schedule_work_shift.id = ?", id).Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ws, &apperrors.WorkShiftNotFound{}
		}
		return ws, fmt.Errorf("WorkShiftRepository - Get - NewSelect: %w", err)
	}

	return ws, nil
}

func (r *WorkShiftRepository) Store(ctx context.Context, workShift schedule_entity.ScheduleWorkShift) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		if workShift.ID == 0 {
			err := r.insertScheduleWorkShift(ctx, tx, &workShift)
			if err != nil {
				return fmt.Errorf("WorkShiftRepository - Store - insertScheduleWorkShift: %w", err)
			}
		} else {
			err := r.updateScheduleWorkShift(ctx, tx, &workShift)
			if err != nil {
				return fmt.Errorf("WorkShiftRepository - Store - updateScheduleWorkShift: %w", err)
			}
		}

		err := r.deleteNotInIDEvents(ctx, tx, workShift.ID, workShift.GetEventIDs())
		if err != nil {
			return fmt.Errorf("WorkShiftRepository - Store - deleteNotInIDEvents: %w", err)
		}

		for ix := range workShift.Events {
			workShift.Events[ix].WorkShiftID = workShift.ID
		}

		err = r.SaveEvents(ctx, workShift.Events)
		if err != nil {
			return fmt.Errorf("WorkShiftRepository - Store - SaveEvents: %w", err)
		}

		return nil
	})
}

func (r *WorkShiftRepository) insertScheduleWorkShift(ctx context.Context, tx bun.Tx, ws *schedule_entity.ScheduleWorkShift) error {
	_, err := tx.NewInsert().Model(ws).Exec(ctx)
	return err
}

func (r *WorkShiftRepository) updateScheduleWorkShift(ctx context.Context, tx bun.Tx, ws *schedule_entity.ScheduleWorkShift) error {
	_, err := tx.NewUpdate().Model(ws).WherePK().Exec(ctx)
	return err
}

func (r *WorkShiftRepository) deleteNotInIDEvents(ctx context.Context, tx bun.Tx, dayID int, ids []int) error {
	query := tx.
		NewDelete().
		Model((*schedule_entity.ScheduleShiftDayEvent)(nil)).
		Where("work_shift_id = ?", dayID)

	if len(ids) > 0 {
		query.Where("id not in (?)", bun.In(ids))
	}

	_, err := query.Exec(ctx)
	return err
}

func (r *WorkShiftRepository) SaveEvents(ctx context.Context, events []*schedule_entity.ScheduleShiftDayEvent) error {

	if len(events) > 0 {
		_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewMerge().Model(new(schedule_entity.ScheduleShiftDayEvent)).
			With("_data", r.db.NewValues(&events)).
			Using("_data").
			On("schedule_shift_day_event.id = _data.id").
			WhenUpdate("MATCHED", func(q *bun.UpdateQuery) *bun.UpdateQuery {
				return q.Set("work_shift_id = _data.work_shift_id").
					Set("event_type_id = _data.event_type_id").
					Set("begin = _data.begin").
					Set("? = ?", bun.Ident("end"), bun.Safe("_data.end"))
			}).
			WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
				return q.Value("work_shift_id", "_data.work_shift_id").
					Value("event_type_id", "_data.event_type_id").
					Value("begin", "_data.begin").
					Value("end", "_data.end")
			}).
			Exec(ctx)

		return err
	}

	return nil
}

func (r *WorkShiftRepository) InsertEvents(ctx context.Context, events []schedule_entity.ScheduleShiftDayEvent) error {
	if _, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(&events).
		Exec(ctx); err != nil {
		return fmt.Errorf("NewInsert: %w", err)
	}

	return nil
}

func (r *WorkShiftRepository) DeleteEvents(ctx context.Context, IDs []int) error {
	if _, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewDelete().
		Model((*schedule_entity.ScheduleShiftDayEvent)(nil)).
		Where("id IN (?)", bun.In(IDs)).
		Exec(ctx); err != nil {
		return fmt.Errorf("NewDelete: %w", err)
	}

	return nil
}
