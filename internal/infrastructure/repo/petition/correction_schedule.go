package petition_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_correction_schedule_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule"
	petition_correction_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

func (r *Repository) GetCorrectionSchedule(ctx context.Context, petitionID int) (
	*petition_correction_schedule_entity.PetitionCorrectionSchedule, error) {

	correctionSchedule := &petition_correction_schedule_entity.PetitionCorrectionSchedule{}

	query := r.db.NewSelect().
		Model(correctionSchedule).
		Relation("Operator", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio", "location_id", "fte")
		}).
		Relation("Operator.Location", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Performer").
		Relation("Petition.Author.Post").
		Relation("Petition.Watchers").
		Relation("Petition.Approvers").
		Relation("Petition.Comments", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("created_at ASC")
		}).
		Relation("Petition.Comments.Author.Role").
		Relation("Petition.Changes.Employee").
		Relation("Petition.ScheduleShifts.Project.Group").
		Relation("Petition.ScheduleShifts.Project.EmployeeRoles.Employee").
		Relation("Petition.ScheduleShifts.Employee").
		Relation("Petition.ScheduleShifts.Days", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("day ASC")
		}).
		Relation("Petition.ScheduleShifts.Days.DayType").
		Relation("Petition.ScheduleShifts.Days.Shift").
		Relation("Petition.ScheduleShifts.Days.WorkShifts.Day").
		Where("petition_correction_schedule.petition_id = ?", petitionID)

	err := query.Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return correctionSchedule, &apperrors.PetitionNotFound{ID: petitionID}
		}
		return correctionSchedule, err
	}

	return correctionSchedule, nil
}

func (r *Repository) FindOpenedOrApproved(
	ctx context.Context,
	beginAt, endAt time.Time,
	petitionTypes []petition_entity.TypeID,
	operatorID int) (
	[]*petition_correction_schedule_entity.PetitionCorrectionSchedule, error) {

	var correctionScheduleList []*petition_correction_schedule_entity.PetitionCorrectionSchedule

	query := r.db.NewSelect().
		Model(&correctionScheduleList).
		Relation("Operator", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio", "location_id")
		}).
		Relation("Operator.Location", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Performer").
		Relation("Petition.Author.Post").
		Relation("Petition.Watchers").
		Relation("Petition.Approvers").
		Relation("Petition.Comments", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("created_at ASC")
		}).
		Relation("Petition.Comments.Author.Role").
		Relation("Petition.Changes.Employee").
		Relation("Petition.ScheduleShifts.Project.Group").
		Relation("Petition.ScheduleShifts.Project.EmployeeRoles.Employee").
		Relation("Petition.ScheduleShifts.Employee").
		Relation("Petition.ScheduleShifts.Days", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("day ASC")
		}).
		Relation("Petition.ScheduleShifts.Days.DayType").
		Relation("Petition.ScheduleShifts.Days.Shift").
		Relation("Petition.ScheduleShifts.Days.WorkShifts.Day")

	// 1. Фильтруем по полям Петиции (алиас "petition" из Relation)
	query.Where("petition.type_id IN (?)", bun.In(petitionTypes)).
		Where("petition.status_id NOT IN (?)", bun.In(petition_entity.FinalStatusList))

	// 2. Фильтруем по оператору (основная таблица)
	query.Where("petition_correction_schedule.operator_id = ?", operatorID)

	// 3. Фильтруем по датам внутри Many-to-Many связи
	query.Where(`EXISTS (
		SELECT 1 FROM petition_schedule_shifts pss
		JOIN schedule_shifts ss ON ss.id = pss.schedule_shift_id
		WHERE pss.petition_id = petition.id
		  AND ss.begin_at >= ? 
		  AND ss.end_at <= ?
	)`, beginAt, endAt)

	err := query.Scan(ctx)
	if err != nil {
		return nil, err
	}

	return correctionScheduleList, nil
}

func (r *Repository) CreateCorrectionSchedule(
	ctx context.Context,
	correction *petition_correction_schedule_entity.PetitionCorrectionSchedule) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewInsert().Model(correction).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetCorrectionScheduleList(
	ctx context.Context,
	reqData *petition_correction_schedule_dto.GetCorrectionScheduleListRequest,
	pagination *paginate.Pagination,
) ([]*petition_correction_schedule_entity.PetitionCorrectionSchedule, error) {

	var correctionList []*petition_correction_schedule_entity.PetitionCorrectionSchedule

	// 1. Готовим "внутреннее ядро" (фильтры + джоины + DISTINCT)
	innerQuery, err := r.prepareInnerCorrectionQuery(reqData)
	if err != nil {
		return nil, err
	}

	// Применяем права доступа к внутреннему запросу
	err = r.accessByRoleScheduleCorrection(ctx, innerQuery, reqData.User.ID)
	if err != nil {
		return nil, err
	}

	// 2. Создаем внешнюю обертку. Используем JOIN с подзапросом, чтобы избежать конфликта имен.
	mainQuery := r.db.NewSelect().
		Model(&correctionList).
		Join("JOIN (?) AS sub ON sub.id = petition_correction_schedule.id", innerQuery)

	// 3. Пагинация (Часть 1: Подсчет уникальных записей)
	if pagination != nil {
		if err = pagination.CalculatePagesCount(ctx, mainQuery); err != nil {
			return nil, err
		}
		if pagination.PageCounter < pagination.CurrentPage {
			return correctionList, nil
		}
	}

	// 4. Глобальная сортировка (используем префикс sub. для полей из подзапроса)
	if reqData.Sorting != nil && reqData.Sorting.Field != "" {
		sortType := "ASC"
		if strings.ToUpper(reqData.Sorting.Type) == "DESC" {
			sortType = "DESC"
		}

		var sortField string
		switch reqData.Sorting.Field {
		case "id":
			sortField = "sub.petition__id"
		case "created_at":
			sortField = "sub.petition__created_at"
		case "author":
			sortField = "sub.author_fio"
		case "location":
			sortField = "sub.loc_title"
		case "status":
			sortField = "sub.status_title"
		case "performer":
			sortField = "sub.performer_fio"
		case "project":
			sortField = "sub.pr_title"
		case "group":
			sortField = "sub.pg_title"
		case "range":
			sortField = "sub.ss_begin_at"
		case "operator":
			sortField = "sub.operator_fio"
		}

		if sortField != "" {
			mainQuery.OrderExpr(sortField + " " + sortType)
		}
	} else {
		mainQuery.OrderExpr("sub.petition__created_at DESC")
	}

	// 5. Пагинация (Часть 2: Лимиты)
	if pagination != nil {
		mainQuery = pagination.AddPagination(mainQuery)
	}

	// 6. Подгружаем все отношения для финальной структуры
	mainQuery.Relation("Operator").
		Relation("Operator.Location").
		Relation("Petition").
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Author").
		Relation("Petition.Performer").
		Relation("Petition.Watchers").
		Relation("Petition.Comments").
		Relation("Petition.ScheduleShifts.Project.Group").
		Relation("Petition.ScheduleShifts.Days")

	err = mainQuery.Scan(ctx)
	if err != nil {
		return nil, err
	}

	return correctionList, nil
}

func (r *Repository) prepareInnerCorrectionQuery(
	reqData *petition_correction_schedule_dto.GetCorrectionScheduleListRequest,
) (*bun.SelectQuery, error) {

	model := (*petition_correction_schedule_entity.PetitionCorrectionSchedule)(nil)

	query := r.db.NewSelect().
		Model(model).
		Column("petition_correction_schedule.id").
		// Экспортируем данные для внешней сортировки (пробрасываем наверх)
		ColumnExpr("petition.created_at AS petition__created_at").
		ColumnExpr("petition.id AS petition__id").
		ColumnExpr("author.fio AS author_fio").
		ColumnExpr("performer.fio AS performer_fio").
		ColumnExpr("operator.fio AS operator_fio").
		ColumnExpr("loc.title AS loc_title").
		ColumnExpr("st.title AS status_title").
		ColumnExpr("pr.title AS pr_title").
		ColumnExpr("pg.title AS pg_title").
		ColumnExpr("ss.begin_at AS ss_begin_at").
		// Джоины для фильтров и сортировки
		Join("JOIN petitions AS petition ON petition.id = petition_correction_schedule.petition_id").
		Join("LEFT JOIN employees AS author ON author.id = petition.author_id").
		Join("LEFT JOIN employees AS performer ON performer.id = petition.performer_id").
		Join("LEFT JOIN employees AS operator ON operator.id = petition_correction_schedule.operator_id").
		Join("LEFT JOIN employee_locations AS loc ON loc.id = operator.location_id").
		Join("LEFT JOIN petition_statuses AS st ON st.id = petition.status_id").
		Join("LEFT JOIN petition_schedule_shifts AS pss ON pss.petition_id = petition.id").
		Join("LEFT JOIN schedule_shifts AS ss ON ss.id = pss.schedule_shift_id").
		Join("LEFT JOIN projects AS pr ON pr.id = ss.project_id").
		Join("LEFT JOIN project_groups AS pg ON pg.id = pr.group_id")

	// Обязательно для PostgreSQL при использовании JOIN m2m
	query.DistinctOn("petition_correction_schedule.id")
	query.OrderExpr("petition_correction_schedule.id ASC")

	if reqData.PetitionID != 0 {
		query.Where("petition.id = ?", reqData.PetitionID)
	}
	if len(reqData.StatusIDList) > 0 {
		query.Where("petition.status_id IN (?)", bun.In(reqData.StatusIDList))
	}
	if len(reqData.ExcludeStatusIDList) > 0 {
		query.Where("petition.status_id NOT IN (?)", bun.In(reqData.ExcludeStatusIDList))
	}
	if len(reqData.TypeIDList) > 0 {
		query.Where("petition.type_id IN (?)", bun.In(reqData.TypeIDList))
	}
	if len(reqData.PerformerIDList) > 0 {
		query.Where("petition.performer_id IN (?)", bun.In(reqData.PerformerIDList))
	}
	if len(reqData.OperatorIDList) > 0 {
		query.Where("petition_correction_schedule.operator_id IN (?)", bun.In(reqData.OperatorIDList))
	}
	if len(reqData.LocationIDList) > 0 {
		query.Where("operator.location_id IN (?)", bun.In(reqData.LocationIDList))
	}
	if len(reqData.ProjectIDList) > 0 {
		query.Where("ss.project_id IN (?)", bun.In(reqData.ProjectIDList))
	}
	if len(reqData.ProjectGroupIDList) > 0 {
		query.Where("pr.group_id IN (?)", bun.In(reqData.ProjectGroupIDList))
	}

	if !reqData.PetitionBeginAt.IsZero() && !reqData.PetitionEndAt.IsZero() {
		query.Where("petition.created_at BETWEEN ? AND ?", reqData.PetitionBeginAt, reqData.PetitionEndAt)
	}

	if !reqData.ScheduleBeginAt.IsZero() && !reqData.ScheduleEndAt.IsZero() {
		query.Where("ss.begin_at <= ?", reqData.ScheduleEndAt).
			Where("ss.end_at >= ?", reqData.ScheduleBeginAt)
	}

	return query, nil
}

func (r *Repository) accessByRoleScheduleCorrection(ctx context.Context, query *bun.SelectQuery, employeeID int) error {
	employee, err := r.employeeRepo.Get(ctx, employeeID)
	if err != nil {
		return fmt.Errorf("employeeRepo.Get: %w", err)
	}

	if employee.Role.IsAdmin() || employee.Role.IsPlan() {
		return nil
	}

	var projectIDList []int
	if employee.Role.IsSv() || employee.Role.IsRg() {
		var employeeProjects []*project_entity.ProjectEmployeeRole
		if err := r.db.NewSelect().Model(&employeeProjects).Where("employee_id = ?", employee.ID).Scan(ctx); err != nil {
			return fmt.Errorf("project_employee_role.Scan: %w", err)
		}
		for _, ep := range employeeProjects {
			if (employee.Role.IsSv() && ep.IsSv()) || (employee.Role.IsRg() && ep.IsRg()) {
				projectIDList = append(projectIDList, ep.ProjectID)
			}
		}
	}

	if len(projectIDList) > 0 {
		query.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("petition.author_id = ?", employee.ID).
				WhereOr("petition_correction_schedule.operator_id = ?", employee.ID).
				WhereOr("petition.performer_id = ?", employee.ID).
				WhereOr("ss.employee_id = ?", employee.ID).
				WhereOr("ss.project_id IN (?)", bun.In(projectIDList))
		})
	} else {
		query.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			if employee.Role.IsOp() {
				return q.Where("petition_correction_schedule.operator_id = ?", employee.ID).
					WhereOr("ss.employee_id = ?", employee.ID)
			}
			return q.Where("petition.author_id = ?", employee.ID).
				WhereOr("petition.performer_id = ?", employee.ID)
		})
	}

	return nil
}

func (r *Repository) GetCorrectionScheduleListByFilter(
	ctx context.Context,
	filter *petition_correction_schedule_models.CorrectionScheduleFilter,
) ([]*petition_correction_schedule_entity.PetitionCorrectionSchedule, error) {

	var correctionList []*petition_correction_schedule_entity.PetitionCorrectionSchedule

	query := r.getter.DefaultTrOrDB(ctx, r.db).
		NewSelect().
		Model(&correctionList).
		Relation("Petition.Status").
		Relation("Petition.ScheduleShifts.Days.WorkShifts").
		Relation("Operator")

	if len(filter.OperatorIDList) > 0 {
		query.Where("petition_correction_schedule.operator_id IN (?)", bun.In(filter.OperatorIDList))
	}
	if len(filter.TypeIDList) > 0 {
		query.Where("petition.type_id IN (?)", bun.In(filter.TypeIDList))
	}
	if len(filter.ExcludeStatusIDList) > 0 {
		query.Where("petition.status_id NOT IN (?)", bun.In(filter.ExcludeStatusIDList))
	}
	if len(filter.StatusIDList) > 0 {
		query.Where("petition.status_id IN (?)", bun.In(filter.StatusIDList))
	}

	if err := query.Scan(ctx); err != nil {
		return nil, err
	}

	return correctionList, nil
}
