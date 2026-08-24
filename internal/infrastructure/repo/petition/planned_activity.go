package petition_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	petition_repo_models "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/petition/models"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

func (r *Repository) CreatePlannedActivity(ctx context.Context, plannedActivity *entity.PetitionPlannedActivity) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		_, err := tx.
			NewInsert().
			Model(plannedActivity).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("NewInsert: %w", err)
		}

		eventList := plannedActivity.SetIDToEntities()

		err = r.createPlannedActivityEventList(ctx, tx, eventList)
		if err != nil {
			return fmt.Errorf("r.createPlannedActivityEventList: %w", err)
		}

		paEmployeeList := petition_repo_models.NewPetitionPlannedActivityEmployeeList(eventList)

		err = r.createPetitionPlannedActivityEmployeeList(ctx, tx, paEmployeeList)
		if err != nil {
			return fmt.Errorf("r.createPetitionPlannedActivityEmployeeList: %w", err)
		}

		return nil
	})
}

func (r *Repository) createPlannedActivityEventList(ctx context.Context, tx bun.Tx, paEventList []*entity.PetitionPlannedActivityEvent) error {

	_, err := tx.
		NewInsert().
		Model(&paEventList).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil

}

func (r *Repository) createPetitionPlannedActivityEmployeeList(ctx context.Context, tx bun.Tx, paEmployeeList []*petition_repo_models.PetitionPlannedActivityEmployee) error {

	_, err := tx.
		NewInsert().
		Model(&paEmployeeList).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil

}

func (r *Repository) GetPlannedActivityList(
	ctx context.Context,
	reqData *dto.GetPlannedActivityListRequest,
	pagination *paginate.Pagination,
) ([]*entity.PetitionPlannedActivity, error) {

	var petitions []*entity.PetitionPlannedActivity

	innerQuery, err := r.prepareInnerPlannedActivityQuery(reqData)
	if err != nil {
		return nil, err
	}

	mainQuery := r.db.NewSelect().
		Model(&petitions).
		Join("JOIN (?) AS sub ON sub.id = petition_planned_activity.id", innerQuery)

	if pagination != nil {
		if err = pagination.CalculatePagesCount(ctx, mainQuery); err != nil {
			return nil, err
		}
		if pagination.PageCounter < pagination.CurrentPage {
			return petitions, nil
		}
	}

	if reqData.Sorting != nil && reqData.Sorting.Field != "" {
		sortType := "ASC"
		if strings.ToUpper(reqData.Sorting.Type) == "DESC" {
			sortType = "DESC"
		}

		var sortField string
		switch reqData.Sorting.Field {
		case "petition_id":
			sortField = "sub.petition_id"
		case "created_at":
			sortField = "sub.petition_created_at"
		case "author":
			sortField = "sub.author_fio"
		case "performer":
			sortField = "sub.performer_fio"
		case "status":
			sortField = "sub.status_title"
		case "event": // Новое поле из UseCase
			sortField = "sub.event_title"
		case "dates": // Новое поле из UseCase
			sortField = "sub.event_begin"
		}

		if sortField != "" {
			mainQuery.OrderExpr(sortField + " " + sortType)
		}
	} else {
		mainQuery.OrderExpr("sub.petition_created_at DESC")
	}

	if pagination != nil {
		mainQuery = pagination.AddPagination(mainQuery)
	}

	mainQuery.Relation("Petition").
		Relation("Petition.Author").
		Relation("Petition.Performer").
		Relation("Petition.Status").
		Relation("PlannedActivityEvents", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("begin ASC")
		}).
		Relation("PlannedActivityEvents.EventType").
		Relation("PlannedActivityEvents.Employees")

	err = mainQuery.Scan(ctx)
	if err != nil {
		return nil, err
	}

	return petitions, nil
}

func (r *Repository) prepareInnerPlannedActivityQuery(
	reqData *dto.GetPlannedActivityListRequest,
) (*bun.SelectQuery, error) {

	model := (*entity.PetitionPlannedActivity)(nil)

	query := r.db.NewSelect().
		Model(model).
		Column("petition_planned_activity.id").
		ColumnExpr("petition.id AS petition_id").
		ColumnExpr("petition.created_at AS petition_created_at").
		ColumnExpr("author.fio AS author_fio").
		ColumnExpr("performer.fio AS performer_fio").
		ColumnExpr("status.title AS status_title").
		ColumnExpr("et.title AS event_title").
		ColumnExpr("ppae.begin AS event_begin").
		Join("JOIN petitions AS petition ON petition.id = petition_planned_activity.petition_id").
		Join("LEFT JOIN employees AS author ON author.id = petition.author_id").
		Join("LEFT JOIN employees AS performer ON performer.id = petition.performer_id").
		Join("LEFT JOIN petition_statuses AS status ON status.id = petition.status_id").
		Join("LEFT JOIN petition_planned_activity_events AS ppae ON ppae.planned_activity_id = petition_planned_activity.id").
		Join("LEFT JOIN schedule_event_types AS et ON et.id = ppae.event_type_id")

	query.DistinctOn("petition_planned_activity.id")
	query.OrderExpr("petition_planned_activity.id ASC")

	// --- Фильтрация ---
	if !reqData.Begin.IsZero() && !reqData.End.IsZero() {
		reqData.SetDate()
		query.Where("petition.created_at BETWEEN ? AND ?", reqData.Begin, reqData.End)
	}

	if len(reqData.PetitionIDList) > 0 {
		query.Where("petition.id IN (?)", bun.In(reqData.PetitionIDList))
	}

	if len(reqData.StatusIDList) > 0 {
		query.Where("petition.status_id IN (?)", bun.In(reqData.StatusIDList))
	}

	if len(reqData.EventTypeIDList) > 0 {
		query.Where("ppae.event_type_id IN (?)", bun.In(reqData.EventTypeIDList))
	}

	if len(reqData.AuthorIDList) > 0 {
		query.Where("petition.author_id IN (?)", bun.In(reqData.AuthorIDList))
	}

	if len(reqData.PerformerIDList) > 0 {
		query.Where("petition.performer_id IN (?)", bun.In(reqData.PerformerIDList))
	}

	return query, nil
}

func (r *Repository) GetTaskList(ctx context.Context) ([]*entity.PetitionPlannedActivity, error) {

	var petitions []*entity.PetitionPlannedActivity

	if err := r.db.NewSelect().
		Model(&petitions).
		Relation("PlannedActivityEvents").
		Relation("Petition").
		Where("petition.status_id NOT IN (?)", bun.In(petition_entity.OverdueStatuses)).
		Scan(ctx); err != nil {
		return petitions, err
	}

	return petitions, nil
}

func (r *Repository) GetPlannedActivity(ctx context.Context, petitionID int) (*entity.PetitionPlannedActivity, error) {
	petitionPlanned := &entity.PetitionPlannedActivity{}

	query := r.db.NewSelect().
		Model(petitionPlanned).
		Relation("Petition").
		Relation("Petition.Author").
		Relation("Petition.Author.Post", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("title")
		}).
		Relation("Petition.Performer").
		Relation("Petition.Status").
		Relation("Petition.Type").
		Relation("Petition.Watchers").
		Relation("Petition.Approvers").
		Relation("Petition.Comments", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("petition_comment.created_at ASC")
		}).
		Relation("Petition.Comments.Author.Role").
		Relation("Petition.Changes").
		Relation("Petition.Changes.Employee").
		Relation("PlannedActivityEvents", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("begin ASC")
		}).
		Relation("PlannedActivityEvents.EventType", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "title")
		}).
		Relation("PlannedActivityEvents.Employees", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio")
		}).
		Where("petition_planned_activity.petition_id = ?", petitionID)

	err := query.Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &apperrors.PetitionNotFound{ID: petitionID}
		}
		return nil, err
	}

	return petitionPlanned, nil
}

func (r *Repository) DeletePlannedActivityEmployee(ctx context.Context, reqData *dto.DeletePlannedActivityRequest) error {
	_, err := r.db.NewDelete().
		Model((*petition_repo_models.PetitionPlannedActivityEmployee)(nil)).
		Where("planned_activity_event_id = ?", reqData.EventID).
		Where("employee_id = ?", reqData.EmployeeID).
		Exec(ctx)

	if err != nil {
		return err
	}
	return nil
}
