package petition_planned_activity_usecase

import (
	"context"
	"time"

	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/interfaces_mock.go -package=petition_planned_activity_mocks

type iPetitionRepo interface {
	CreatePetition(ctx context.Context, petition *petition_entity.Petition) error
	UpdatePetition(ctx context.Context, petition *petition_entity.Petition) error

	iPlannedActivityRepo
	iPetitionCommentRepo
	iPetitionChangeRepo
	iPetitionWatcherRepo
}

type iPlannedActivityRepo interface {
	CreatePlannedActivity(ctx context.Context, plannedActivity *entity.PetitionPlannedActivity) error
	GetPlannedActivityList(
		ctx context.Context,
		reqData *dto.GetPlannedActivityListRequest,
		pagination *paginate.Pagination,
	) ([]*entity.PetitionPlannedActivity, error)
	GetPlannedActivity(ctx context.Context, petitionID int) (*entity.PetitionPlannedActivity, error)
	DeletePlannedActivityEmployee(ctx context.Context, reqData *dto.DeletePlannedActivityRequest) error
}

type iPetitionCommentRepo interface {
	CreateComment(ctx context.Context, comment *petition_entity.PetitionComment) error
}

type iPetitionChangeRepo interface {
	CreateChangeList(ctx context.Context, changeList []*petition_entity.PetitionChange) error
}

type iPetitionWatcherRepo interface {
	UpsertWatchers(ctx context.Context, petition *petition_entity.Petition) error
}

type iShiftDayRepo interface {
	FindByOperatorDates(ctx context.Context, employeeID, typeID int, dates []time.Time) ([]*schedule_entity.ScheduleShiftDay, error)
	FindByOperators(ctx context.Context, employeeIDs []int, beginAt, endAt time.Time, typeID int) ([]schedule_entity.ScheduleShiftDay, error)
}

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}

type iWorkShiftRepo interface {
	InsertEvents(ctx context.Context, events []schedule_entity.ScheduleShiftDayEvent) error
	DeleteEvents(ctx context.Context, IDs []int) error
}

type iPetitionUC interface {
	Transition(ctx context.Context, transitionPetition petition_usecase.IPetitionTransition, reqData *petition_dto.TransitionRequest) error
}
