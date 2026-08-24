package schedule_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
)

type ShiftDayRepository struct {
	db            *postgres.Postgres
	getter        *trmbun.CtxGetter
	workShiftRepo *WorkShiftRepository
}

func NewShiftDayRepository(db *postgres.Postgres, getter *trmbun.CtxGetter, workShiftRepo *WorkShiftRepository) *ShiftDayRepository {
	return &ShiftDayRepository{
		db:            db,
		getter:        getter,
		workShiftRepo: workShiftRepo,
	}
}

func (r *ShiftDayRepository) Get(ctx context.Context, id int) (schedule_entity.ScheduleShiftDay, error) {
	day := schedule_entity.ScheduleShiftDay{}
	err := r.db.NewSelect().Model(&day).
		Relation("DayType").
		Relation("Shift.Employee.Location").
		Relation("Shift.Project.ProjectLimitExchanges").
		Relation("Shift.Project.Group").
		Relation("WorkShifts.Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Relation("WorkShifts.Events.EventType").
		Relation("WorkShifts.Day.Shift.Employee").
		Where("schedule_shift_day.id = ?", id).Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return day, &apperrors.ScheduleShiftDayNotFound{ID: id}
		}
		return day, fmt.Errorf("ShiftDayRepository - Get - NewSelect: %w", err)
	}

	return day, nil
}

func (r *ShiftDayRepository) GetByOperatorDate(ctx context.Context, employeeID, typeID int, date time.Time) (schedule_entity.ScheduleShiftDay, error) {
	day := schedule_entity.ScheduleShiftDay{}
	if err := r.db.NewSelect().Model(&day).
		Relation("DayType").
		Relation("Shift.Project.ProjectLimitExchanges").
		Relation("WorkShifts.Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Relation("WorkShifts.Events.EventType").
		Relation("WorkShifts.Day.Shift.Employee").
		Where("Shift.employee_id = ?", employeeID).
		Where("Shift.type = ?", typeID).
		Where("schedule_shift_day.day = ?", date).
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return day, &apperrors.ScheduleShiftDayNotExist{}
		}
		return day, fmt.Errorf("ShiftDayRepository - GetByOperatorDate - NewSelect: %w", err)
	}

	return day, nil
}

func (r *ShiftDayRepository) GetSiblings(ctx context.Context, day schedule_entity.ScheduleShiftDay) ([]schedule_entity.ScheduleShiftDay, error) {
	var days []schedule_entity.ScheduleShiftDay
	err := r.db.NewSelect().Model(&days).
		Relation("DayType").
		Relation("Shift").
		Relation("WorkShifts").
		Join("INNER JOIN schedule_shifts ss on schedule_shift_day.shift_id = ss.id").
		Where("(ss.employee_id = ? OR (ss.employee_id IS NULL AND ss.agent = ?))", day.Shift.EmployeeID, day.Shift.Agent).
		Where("ss.is_publish = ?", day.Shift.IsPublish).
		Where("ss.type = ?", day.Shift.Type).
		WhereGroup("AND", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("schedule_shift_day.id = ?", day.ID).
				WhereOr("schedule_shift_day.day = ?", day.Day.AddDate(0, 0, -1)).
				WhereOr("schedule_shift_day.day = ?", day.Day.AddDate(0, 0, 1))
		}).
		Order("schedule_shift_day.day asc").
		Scan(ctx)

	if err != nil {
		return days, fmt.Errorf("ShiftDayRepository - GetSiblings - NewSelect: %w", err)
	}

	return days, nil
}

func (r *ShiftDayRepository) FindByOperatorDates(ctx context.Context, employeeID, typeID int, dates []time.Time) ([]*schedule_entity.ScheduleShiftDay, error) {
	var shiftDays []*schedule_entity.ScheduleShiftDay

	err := r.db.NewSelect().
		Model(&shiftDays).
		Relation("DayType").
		Relation("Shift.Employee").
		Relation("Shift.Project", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("Shift.Project.ProjectLimitExchanges.Project", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("Shift.Days.WorkShifts.Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Relation("WorkShifts.Day").
		Relation("WorkShifts.Events.EventType", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title", "name")
		}).
		Relation("WorkShifts.Events.WorkShift", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "day_id")
		}).
		Relation("WorkShifts.Events.WorkShift.Day", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "day")
		}).
		Where("shift.employee_id = ?", employeeID).
		Where("shift.type = ?", typeID).
		Where("schedule_shift_day.day in (?)", bun.In(dates)).
		Scan(ctx)

	if err != nil {
		return shiftDays, err
	}

	return shiftDays, nil
}

func (r *ShiftDayRepository) FindByOperators(ctx context.Context, employeeIDs []int, beginAt, endAt time.Time, typeID int) ([]schedule_entity.ScheduleShiftDay, error) {
	var shiftDays []schedule_entity.ScheduleShiftDay

	err := r.db.NewSelect().
		Model(&shiftDays).
		Relation("DayType").
		Relation("Shift.Employee").
		Relation("Shift.Days").
		Relation("WorkShifts.Events", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Order("begin")
		}).
		Relation("WorkShifts.Events.EventType").
		Where("shift.employee_id in (?)", bun.In(employeeIDs)).
		Where("shift.type = ?", typeID).
		Where("schedule_shift_day.day >= ?", beginAt).
		Where("schedule_shift_day.day <= ?", endAt).
		Scan(ctx)

	if err != nil {
		return shiftDays, fmt.Errorf("ShiftDayRepository - FindByOperators - NewSelect: %w", err)
	}

	return shiftDays, nil
}

func (r *ShiftDayRepository) Store(ctx context.Context, day schedule_entity.ScheduleShiftDay) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		if day.ID == 0 {
			err := r.insertScheduleShiftDay(ctx, tx, &day)
			if err != nil {
				return fmt.Errorf("ShiftDayRepository - Store - insertScheduleShiftDay: %w", err)
			}
		} else {
			err := r.updateScheduleShiftDay(ctx, tx, &day)
			if err != nil {
				return fmt.Errorf("ShiftDayRepository - Store - updateScheduleShiftDay: %w", err)
			}
		}

		err := r.deleteScheduleWorkShifts(ctx, tx, day.ID, day.GetWorkShiftIDs())
		if err != nil {
			return fmt.Errorf("ShiftDayRepository - Store - deleteScheduleWorkShifts: %w", err)
		}
		for _, ws := range day.WorkShifts {
			ws.DayID = day.ID
			err = r.workShiftRepo.Store(ctx, *ws)
			if err != nil {
				return fmt.Errorf("ShiftDayRepository - Store - r.workShiftRepo.Store: %w", err)
			}
		}

		return nil
	})
}

func (r *ShiftDayRepository) insertScheduleShiftDay(ctx context.Context, tx bun.Tx, day *schedule_entity.ScheduleShiftDay) error {
	_, err := tx.NewInsert().Model(day).Exec(ctx)
	return err
}

func (r *ShiftDayRepository) updateScheduleShiftDay(ctx context.Context, tx bun.Tx, day *schedule_entity.ScheduleShiftDay) error {
	_, err := tx.NewUpdate().Model(day).WherePK().Exec(ctx)
	return err
}

func (r *ShiftDayRepository) deleteScheduleWorkShifts(ctx context.Context, tx bun.Tx, dayID int, ids []int) error {
	query := tx.
		NewDelete().
		Model((*schedule_entity.ScheduleWorkShift)(nil)).
		Where("day_id = ?", dayID)

	if len(ids) > 0 {
		query.Where("id not in (?)", bun.In(ids))
	}

	_, err := query.Exec(ctx)
	return err
}

func (r *ShiftDayRepository) FindRealShiftDays(ctx context.Context, beginAt, endAt time.Time, projectIDs, employeeIDs, projectGroupIDs, locationIDs []int, ignoreFiredEmployee bool) ([]schedule_entity.ScheduleShiftDay, error) {
	var scheduleShiftDayList []schedule_entity.ScheduleShiftDay

	query := r.db.NewSelect().Model(&scheduleShiftDayList).
		Relation("WorkShifts.Events.EventType").
		Relation("Shift.Employee.Location").
		Relation("Shift.Project.Group").
		Relation("WorkShifts.Day", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Order("day_id", "begin")
		}).
		Relation("DayType").Relation("Shift.Project").
		Join("INNER JOIN schedule_shifts on schedule_shift_day.shift_id = schedule_shifts.id").
		Join("LEFT JOIN schedule_work_shifts on schedule_work_shifts.day_id = schedule_shifts.id").
		Join("LEFT JOIN schedule_shift_day_events on schedule_work_shifts.id = schedule_shift_day_events.work_shift_id").
		Join("INNER JOIN employees on schedule_shifts.employee_id = employees.id").
		Join("INNER JOIN schedule_day_types on schedule_day_types.id = schedule_shift_day.day_type_id").
		Where("schedule_shift_day.day BETWEEN ? AND ?", beginAt, endAt).
		Where("schedule_shifts.type = ?", schedule_entity.TYPE_REAL).
		DistinctOn("schedule_shifts.employee_id, schedule_shift_day.day").
		Order("schedule_shifts.employee_id", "schedule_shift_day.day")

	if locationIDs != nil {
		query.Where("employees.location_id IN (?)", bun.In(locationIDs))
	}
	if ignoreFiredEmployee {
		query.Where("employees.status_id != ?", employee_entity.DismissedStatus)
	}
	if projectIDs != nil {
		query.Where("schedule_shifts.project_id IN (?)", bun.In(projectIDs))
	}
	if len(projectGroupIDs) > 0 {
		query.Where("shift__project.group_id IN (?)", bun.In(projectGroupIDs))
	}
	if employeeIDs != nil {
		query.Where("schedule_shifts.employee_id IN (?)", bun.In(employeeIDs))
	}

	if err := query.Scan(ctx); err != nil {
		return nil, fmt.Errorf("ShiftDayRepository - FindRealShiftDays - NewSelect: %w", err)
	}
	return scheduleShiftDayList, nil
}
