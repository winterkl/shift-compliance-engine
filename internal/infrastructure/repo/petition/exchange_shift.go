package petition_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"
	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

func (r *Repository) GetExchangeByPeriod(
	ctx context.Context,
	begin,
	end time.Time,
	employeeID int,
	statusIDs []int) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error) {

	var exchangeShifts []*petition_exchange_shift_entity.PetitionExchangeShift

	query := r.db.NewSelect().
		Model(&exchangeShifts).
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Author").
		Relation("Petition.ScheduleShifts.Days.DayType").
		Relation("Petition.ScheduleShifts.Days.WorkShifts").
		Relation("ExchangeParticipants.ScheduleShift.Days.DayType").
		Relation("ExchangeParticipants.ScheduleShift.Days.WorkShifts").
		Join("LEFT JOIN petition_schedule_shifts AS pss ON pss.petition_id = petition.id").
		Join("LEFT JOIN schedule_shifts AS authorss ON authorss.id = pss.schedule_shift_id").
		Join("LEFT JOIN petition_exchange_participants AS pep ON pep.exchange_shift_id = petition_exchange_shift.id").
		Join("LEFT JOIN schedule_shifts AS participantss ON participantss.id = pep.schedule_shift_id")

	query.DistinctOn("petition_exchange_shift.id")

	query.Where("petition.type_id = ?", petition_entity.TypeExchangeShift).
		Where("((petition.author_id = ?0 "+
			"AND authorss.begin_at BETWEEN ?1 AND ?2) "+
			"OR "+
			"(participantss.employee_id = ?0 "+
			"AND participantss.begin_at BETWEEN ?1 AND ?2 "+
			"AND pep.status_id NOT IN (?3)))",
			employeeID, begin, end, bun.In(petition_exchange_shift_entity.BadExchangeStatuses))

	if len(statusIDs) > 0 {
		query = query.Where("petition.status_id IN (?)", bun.In(statusIDs))
	}

	query.OrderExpr("petition_exchange_shift.id ASC")
	query.OrderExpr("petition.created_at DESC")

	if err := query.Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return exchangeShifts, nil
}

func (r *Repository) CreateExchangeShift(
	ctx context.Context,
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewInsert().Model(exchangeShift).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetExchangeShift(ctx context.Context, petitionID int) (
	*petition_exchange_shift_entity.PetitionExchangeShift, error) {

	exchangeShift := &petition_exchange_shift_entity.PetitionExchangeShift{}

	query := r.db.NewSelect().
		Model(exchangeShift).
		Relation("Operator", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio", "location_id")
		}).
		Relation("Operator.Location", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("ExchangeParticipants.ScheduleShift.Project.Group").
		Relation("ExchangeParticipants.ScheduleShift.Project.EmployeeRoles.Employee").
		Relation("ExchangeParticipants.ScheduleShift.Employee.Location", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("ExchangeParticipants.ScheduleShift.Employee.Post").
		Relation("ExchangeParticipants.ScheduleShift.Days", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("day ASC")
		}).
		Relation("ExchangeParticipants.ScheduleShift.Days.DayType").
		Relation("ExchangeParticipants.ScheduleShift.Days.Shift").
		Relation("ExchangeParticipants.ScheduleShift.Days.WorkShifts.Day").
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Performer").
		Relation("Petition.Author.Post").
		Relation("Petition.Author.Location").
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
		Where("petition_exchange_shift.petition_id = ?", petitionID)

	err := query.Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return exchangeShift, &apperrors.PetitionNotFound{ID: petitionID}
		}
		return exchangeShift, err
	}

	return exchangeShift, nil
}

func (r *Repository) CreateParticipant(ctx context.Context, participant *petition_exchange_shift_entity.PetitionExchangeParticipants) error {

	if _, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(participant).
		Exec(ctx); err != nil {
		return err
	}

	return nil
}

func (r *Repository) UpdateParticipants(ctx context.Context, participants []*petition_exchange_shift_entity.PetitionExchangeParticipants) error {

	if len(participants) > 0 {
		values := r.db.NewValues(&participants)
		if _, err := r.getter.
			DefaultTrOrDB(ctx, r.db).
			NewUpdate().
			With("_data", values).
			Model((*petition_exchange_shift_entity.PetitionExchangeParticipants)(nil)).
			TableExpr("_data").
			Set("status_id = _data.status_id").
			Where("petition_exchange_participants.id = _data.id").
			Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) GetExchangeShiftList(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
	pagination *paginate.Pagination,
) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error) {

	var exchangeShifts []*petition_exchange_shift_entity.PetitionExchangeShift

	// 1. Готовим "внутреннее ядро" (фильтры + права + DISTINCT)
	innerQuery, err := r.prepareInnerExchangeQuery(reqData)
	if err != nil {
		return nil, err
	}

	err = r.accessByRoleExchange(ctx, innerQuery, reqData.User.ID)
	if err != nil {
		return nil, err
	}

	// 2. Создаем основной запрос.
	mainQuery := r.db.NewSelect().
		Model(&exchangeShifts).
		Join("JOIN (?) AS sub ON sub.id = petition_exchange_shift.id", innerQuery)

	// 3. Пагинация (Часть 1: Подсчет)
	if pagination != nil {
		if err = pagination.CalculatePagesCount(ctx, mainQuery); err != nil {
			return nil, err
		}
		if pagination.PageCounter < pagination.CurrentPage {
			return exchangeShifts, nil
		}
	}

	// 4. Глобальная сортировка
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
		case "project":
			sortField = "sub.p_title"
		case "range":
			sortField = "sub.ss_begin_at"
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

	// 6. Relations
	mainQuery.Relation("Petition").
		Relation("Petition.Author").
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Performer").
		Relation("Operator.Location").
		Relation("Petition.ScheduleShifts.Project.Group").
		Relation("Petition.ScheduleShifts.Days.WorkShifts").
		Relation("ExchangeParticipants.ScheduleShift.Project").
		Relation("ExchangeParticipants.ScheduleShift.Days.WorkShifts")

	err = mainQuery.Scan(ctx)
	if err != nil {
		return nil, err
	}

	return exchangeShifts, nil
}

// prepareInnerExchangeQuery готовит "ядро" запроса: JOIN-ы и фильтры
func (r *Repository) prepareInnerExchangeQuery(
	reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
) (*bun.SelectQuery, error) {

	model := (*petition_exchange_shift_entity.PetitionExchangeShift)(nil)

	query := r.db.NewSelect().
		Model(model).
		Column("petition_exchange_shift.id").
		ColumnExpr("petition.created_at AS petition__created_at").
		ColumnExpr("petition.id AS petition__id").
		ColumnExpr("p.title AS p_title").
		ColumnExpr("ss.begin_at AS ss_begin_at").
		ColumnExpr("author.fio AS author_fio").
		ColumnExpr("loc.title AS loc_title").
		ColumnExpr("st.title AS status_title").
		Join("JOIN petitions AS petition ON petition.id = petition_exchange_shift.petition_id").
		Join("LEFT JOIN employees AS author ON author.id = petition.author_id").
		Join("LEFT JOIN petition_statuses AS st ON st.id = petition.status_id").
		Join("LEFT JOIN employees AS operator ON operator.id = petition_exchange_shift.operator_id").
		Join("LEFT JOIN employee_locations AS loc ON loc.id = operator.location_id").
		Join("LEFT JOIN petition_schedule_shifts AS pss ON pss.petition_id = petition.id").
		Join("LEFT JOIN schedule_shifts AS ss ON ss.id = pss.schedule_shift_id").
		Join("LEFT JOIN projects AS p ON p.id = ss.project_id").
		Join("LEFT JOIN petition_exchange_participants AS pep ON pep.exchange_shift_id = petition_exchange_shift.id").
		Join("LEFT JOIN schedule_shifts AS ssp ON ssp.id = pep.schedule_shift_id").
		Where("petition.type_id = ?", petition_entity.TypeExchangeShift)

	query.DistinctOn("petition_exchange_shift.id")
	query.OrderExpr("petition_exchange_shift.id")

	if !reqData.PetitionBeginAt.IsZero() && !reqData.PetitionEndAt.IsZero() {
		query.Where("petition.created_at BETWEEN ? AND ?", reqData.PetitionBeginAt, reqData.PetitionEndAt)
	}
	if !reqData.ScheduleBeginAt.IsZero() && !reqData.ScheduleEndAt.IsZero() {
		query.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("ss.begin_at <= ? AND ss.end_at >= ?", reqData.ScheduleEndAt, reqData.ScheduleBeginAt).
				WhereOr("ssp.begin_at <= ? AND ssp.end_at >= ?", reqData.ScheduleEndAt, reqData.ScheduleBeginAt)
		})
	}
	if len(reqData.StatusIDList) > 0 {
		query.Where("petition.status_id IN (?)", bun.In(reqData.StatusIDList))
	}
	if reqData.PetitionID != 0 {
		query.Where("petition.id = ?", reqData.PetitionID)
	}
	if len(reqData.ProjectIDList) > 0 {
		query.Where("ss.project_id IN (?)", bun.In(reqData.ProjectIDList))
	}
	if len(reqData.ProjectGroupIDList) > 0 {
		query.Where("p.group_id IN (?)", bun.In(reqData.ProjectGroupIDList))
	}
	if len(reqData.AuthorIDList) > 0 {
		query.Where("petition.author_id IN (?)", bun.In(reqData.AuthorIDList))
	}
	if len(reqData.LocationIDList) > 0 {
		query.Where("operator.location_id IN (?)", bun.In(reqData.LocationIDList))
	}
	if reqData.IsExchangeParticipant {
		query.Where("ssp.employee_id = ?", reqData.User.ID)
	}

	return query, nil
}

func (r *Repository) accessByRoleExchange(ctx context.Context, query *bun.SelectQuery, employeeID int) error {

	whereGroupFunc := func(projectIDs []int, isOp bool) {
		query.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			q.Where("petition.author_id = ?", employeeID)

			if len(projectIDs) > 0 {
				q.WhereOr("ss.project_id IN (?)", bun.In(projectIDs))
			}

			if isOp {
				q.WhereOr("ssp.employee_id = ?", employeeID)
			}
			return q
		})
	}

	employee, err := r.employeeRepo.Get(ctx, employeeID)
	if err != nil {
		return fmt.Errorf("employeeRepo.Get: %w", err)
	}

	if employee.Role.IsAdmin() || employee.Role.IsPlan() {
		return nil
	}

	isOp := employee.Role.IsOp()

	var projectID int
	_ = r.db.NewSelect().
		Table("schedule_shifts").
		Column("project_id").
		Where("employee_id = ?", employeeID).
		Order("begin_at DESC").
		Limit(1).
		Scan(ctx, &projectID)

	if projectID == 0 {
		whereGroupFunc([]int{}, isOp)
		return nil
	}

	projectLinks, err := r.GetLinks(ctx, projectID)
	if err != nil {
		return fmt.Errorf("GetLinks: %w", err)
	}

	projectIDs := lo.Map(projectLinks, func(link *project_entity.ProjectLinkExchanges, _ int) int {
		return link.RelatedProjectID
	})
	projectIDs = append(projectIDs, projectID)

	whereGroupFunc(projectIDs, isOp)

	return nil
}
