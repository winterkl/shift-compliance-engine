package petition_exchange_shift_usecase

import (
	"context"
	"time"

	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/interfaces_mock.go -package=petition_exchange_shift_mocks

type iPetitionRepo interface {
	CreatePetition(ctx context.Context, petition *petition_entity.Petition) error
	CreatePetitionScheduleShift(ctx context.Context, petition *petition_entity.Petition) error
	UpdatePetition(ctx context.Context, petition *petition_entity.Petition) error

	iExchangeRepo
	iPetitionCommentRepo
	iPetitionChangeRepo
}

type iExchangeRepo interface {
	GetExchangeByPeriod(
		ctx context.Context,
		begin,
		end time.Time,
		employeeID int,
		statusIDs []int) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error)
	CreateExchangeShift(
		ctx context.Context,
		correction *petition_exchange_shift_entity.PetitionExchangeShift) error
	GetExchangeShift(ctx context.Context, petitionID int) (
		*petition_exchange_shift_entity.PetitionExchangeShift, error)
	GetExchangeShiftList(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
		pagination *paginate.Pagination,
	) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error)
	CreateParticipant(ctx context.Context, participant *petition_exchange_shift_entity.PetitionExchangeParticipants) error
	UpdateParticipants(ctx context.Context, participants []*petition_exchange_shift_entity.PetitionExchangeParticipants) error
}

type iPetitionCommentRepo interface {
	CreateComment(ctx context.Context, comment *petition_entity.PetitionComment) error
}

type iPetitionChangeRepo interface {
	CreateChangeList(ctx context.Context, changeList []*petition_entity.PetitionChange) error
}

type iShiftDayRepo interface {
	Store(ctx context.Context, day schedule_entity.ScheduleShiftDay) error
	FindByOperatorDates(ctx context.Context, employeeID, typeID int, dates []time.Time) ([]*schedule_entity.ScheduleShiftDay, error)
	GetByOperatorDate(ctx context.Context, employeeID, typeID int, date time.Time) (schedule_entity.ScheduleShiftDay, error)
	Get(ctx context.Context, id int) (schedule_entity.ScheduleShiftDay, error)
}

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
	GetByLogin(ctx context.Context, login string) (employee_entity.Employee, error)
}

type iShiftRepo interface {
	Store(ctx context.Context, shift schedule_entity.ScheduleShift) (schedule_entity.ScheduleShift, error)
	StorePetitionV2(ctx context.Context, shift *schedule_entity.ScheduleShift) (*schedule_entity.ScheduleShift, error)
	FindByID(ctx context.Context, id int) (*schedule_entity.ScheduleShift, error)
}

type iProjectLinkRepo interface {
	GetLinks(ctx context.Context, projectID int) ([]*project_entity.ProjectLinkExchanges, error)
}

type iPetitionUC interface {
	Transition(ctx context.Context, transitionPetition petition_usecase.IPetitionTransition, reqData *petition_dto.TransitionRequest) error
}
