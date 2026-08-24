package petition_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	petition_repo_models "github.com/winterkl/shift-compliance-engine/internal/infrastructure/repo/petition/models"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
)

type Repository struct {
	db           *postgres.Postgres
	getter       *trmbun.CtxGetter
	employeeRepo iEmployeeRepo
}

func New(
	db *postgres.Postgres,
	getter *trmbun.CtxGetter,
	employeeRepo iEmployeeRepo,
) *Repository {
	db.RegisterModel((*petition_repo_models.PetitionScheduleShift)(nil))
	db.RegisterModel((*petition_repo_models.PetitionWatcher)(nil))
	db.RegisterModel((*petition_repo_models.PetitionApprover)(nil))
	db.RegisterModel((*petition_repo_models.PetitionPlannedActivityEmployee)(nil))
	return &Repository{
		db:           db,
		getter:       getter,
		employeeRepo: employeeRepo,
	}
}

func (r *Repository) CreatePetition(ctx context.Context, petition *petition_entity.Petition) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(petition).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) CreatePetitionScheduleShift(ctx context.Context, petition *petition_entity.Petition) error {

	_, err := r.getter.DefaultTrOrDB(ctx, r.db).
		NewInsert().
		Model(new(petition_repo_models.NewPetitionScheduleShiftList(petition))).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetPetition(ctx context.Context, petitionID int) (*petition_entity.Petition, error) {
	petition := &petition_entity.Petition{}

	query := r.db.NewSelect().
		Model(petition).
		Where("petition.id = ?", petitionID).
		Relation("Status").
		Relation("Type").
		Relation("Performer").
		Relation("Author").
		Relation("Watchers").
		Relation("Approvers").
		Relation("Comments", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.OrderExpr("created_at ASC")
		}).
		Relation("Comments.Author.Role").
		Relation("Changes.Employee").
		Relation("ScheduleShifts.Days")

	err := query.Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return petition, &apperrors.PetitionNotFound{ID: petitionID}
		}
		return petition, err
	}

	return petition, nil
}

func (r *Repository) GetPetitionType(ctx context.Context, petitionID int) (petition_entity.TypeID, error) {
	var typeID petition_entity.TypeID

	err := r.db.NewSelect().
		Model((*petition_entity.Petition)(nil)).
		Column("type_id").
		Where("id = ?", petitionID).
		Scan(ctx, &typeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return typeID, &apperrors.PetitionNotFound{ID: petitionID}
		}
	}

	return typeID, err
}

func (r *Repository) UpdatePetition(ctx context.Context, petition *petition_entity.Petition) error {

	_, err := r.getter.
		DefaultTrOrDB(ctx, r.db).
		NewUpdate().
		Model(petition).
		Where("id = ?", petition.ID).
		Exec(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &apperrors.PetitionNotFound{ID: petition.ID}
		}
		return err
	}

	return nil
}

func (r *Repository) GetPetitionPermission(ctx context.Context, petitionID int) (petition_usecase.IPetitionPermission, error) {
	typeID, err := r.GetPetitionType(ctx, petitionID)
	if err != nil {
		return nil, err
	}

	getter, ok := petitionPermissionGetters[typeID]
	if !ok {
		return nil, &apperrors.PetitionIncorrectType{}
	}

	return getter(ctx, r, petitionID)
}

func (r *Repository) GetAuthorSelectList(ctx context.Context, typeID int) ([]*petition_entity.Petition, error) {
	var petition []*petition_entity.Petition

	if err := r.db.NewSelect().
		Model(&petition).
		Relation("Author", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio")
		}).
		Column("id", "author_id").
		Where("type_id = ?", typeID).
		Order("author.fio").
		DistinctOn("author.fio").
		Scan(ctx); err != nil {
		return petition, err
	}

	return petition, nil
}

func (r *Repository) GetPerformerSelectList(ctx context.Context, typeID int) ([]*petition_entity.Petition, error) {
	var petition []*petition_entity.Petition

	if err := r.db.NewSelect().
		Model(&petition).
		Relation("Performer", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Column("id", "fio")
		}).
		Column("id", "performer_id").
		Where("type_id = ?", typeID).
		Where("performer_id IS NOT NULL").
		Order("performer.fio").
		DistinctOn("performer.fio").
		Scan(ctx); err != nil {
		return petition, err
	}

	return petition, nil
}

func (r *Repository) RemovePetitionScheduleShiftDay(ctx context.Context, dayID int) error {
	if _, err := r.db.NewDelete().Model((*schedule_entity.ScheduleShiftDay)(nil)).
		Where("id = ?", dayID).Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *Repository) BulkUpdatePetition(ctx context.Context, petitions []*petition_entity.Petition) error {

	return r.getter.InTx(ctx, nil, r.db, func(ctx context.Context, tx bun.Tx) error {

		_, err := tx.NewUpdate().
			With("_data", tx.NewValues(&petitions)).
			Model((*petition_entity.Petition)(nil)).
			TableExpr("_data").
			Set("status_id = _data.status_id").
			Set("closed_at = _data.closed_at").
			Set("updated_at = _data.updated_at").
			Where("petition.id = _data.id").
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("tx.NewUpdate(Petition): %w", err)
		}

		var comments []*petition_entity.PetitionComment
		var changes []*petition_entity.PetitionChange
		for _, petition := range petitions {
			comments = append(comments, petition.Comments...)
			changes = append(changes, petition.Changes...)
		}
		if len(comments) > 0 {
			_, err = tx.NewMerge().
				Model(new(petition_entity.PetitionComment)).
				With("_data", r.db.NewValues(&comments)).
				Using("_data").
				On("petition_comment.id = _data.id").
				WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
					return q.
						Value("petition_id", "_data.petition_id").
						Value("author_id", "_data.author_id").
						Value("content", "_data.content")
				}).
				Exec(ctx)
			if err != nil {
				return fmt.Errorf("tx.NewMerge(PetitionComment): %w", err)
			}
		}
		if len(changes) > 0 {
			_, err = tx.NewMerge().
				Model(new(petition_entity.PetitionChange)).
				With("_data", r.db.NewValues(&changes)).
				Using("_data").
				On("petition_change.id = _data.id").
				WhenInsert("NOT MATCHED", func(q *bun.InsertQuery) *bun.InsertQuery {
					return q.
						Value("petition_id", "_data.petition_id").
						Value("employee_id", "_data.employee_id").
						Value("created_at", "_data.created_at").
						Value("property_id", "_data.property_id").
						Value("value_from", "_data.value_from").
						Value("value_to", "_data.value_to")
				}).
				Exec(ctx)
			if err != nil {
				return fmt.Errorf("tx.NewMerge(PetitionChange): %w", err)
			}
		}
		return nil
	})
}

func (r *Repository) GetLinks(ctx context.Context, projectID int) ([]*project_entity.ProjectLinkExchanges, error) {
	var links []*project_entity.ProjectLinkExchanges
	err := r.db.NewSelect().
		Model(&links).
		Relation("RelatedProject.Group").
		Relation("RelatedProject.ProjectSettingsExchange").
		Where("project_id = ?", projectID).
		Scan(ctx)
	return links, err
}

func (r *Repository) Create(ctx context.Context, notification domain.Notification) (domain.Notification, error) {
	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewInsert().Model(&notification).Exec(ctx)
	return notification, err
}

type AuditRepository struct {
	db     *postgres.Postgres
	getter *trmbun.CtxGetter
}

func NewAuditRepository(db *postgres.Postgres, getter *trmbun.CtxGetter) *AuditRepository {
	return &AuditRepository{db: db, getter: getter}
}

func (r *AuditRepository) Create(ctx context.Context, logEvent *domain.LogEvent) error {
	_, err := r.getter.DefaultTrOrDB(ctx, r.db).NewInsert().Model(logEvent).Exec(ctx)
	return err
}
