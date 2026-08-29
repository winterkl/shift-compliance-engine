package petition_correction_schedule_usecase

import (
	"context"
	"time"

	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_correction_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_usecase "github.com/winterkl/shift-compliance-engine/internal/domain/petition/usecase"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/interfaces_mock.go -package=petition_correction_schedule_mocks

type iPetitionRepo interface {
	CreatePetition(ctx context.Context, petition *petition_entity.Petition) error
	CreatePetitionScheduleShift(ctx context.Context, petition *petition_entity.Petition) error
	GetPetition(ctx context.Context, petitionID int) (*petition_entity.Petition, error)
	UpdatePetition(ctx context.Context, petition *petition_entity.Petition) error

	iCorrectionScheduleRepo
	iExchangeRepo
	iPetitionCommentRepo
	iPetitionChangeRepo
	iPetitionWatcherRepo
	iPetitionApproverRepo
}

type iCorrectionScheduleRepo interface {
	CreateCorrectionSchedule(ctx context.Context, correction *petition_correction_schedule_entity.PetitionCorrectionSchedule) error
	GetCorrectionSchedule(ctx context.Context, petitionID int) (*petition_correction_schedule_entity.PetitionCorrectionSchedule, error)
	GetCorrectionScheduleList(
		ctx context.Context,
		reqData *petition_correction_schedule_dto.GetCorrectionScheduleListRequest,
		pagination *paginate.Pagination) ([]*petition_correction_schedule_entity.PetitionCorrectionSchedule, error)
	FindOpenedOrApproved(
		ctx context.Context,
		beginAt,
		endAt time.Time,
		petitionTypes []petition_entity.TypeID,
		operatorID int) ([]*petition_correction_schedule_entity.PetitionCorrectionSchedule, error)
}

type iExchangeRepo interface {
	GetExchangeByPeriod(
		ctx context.Context,
		begin,
		end time.Time,
		employeeID int,
		statusIDs []int) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error)
}

type iPetitionCommentRepo interface {
	CreateComment(ctx context.Context, comment *petition_entity.PetitionComment) error
}

type iPetitionChangeRepo interface {
	CreateChange(ctx context.Context, change *petition_entity.PetitionChange) error
	CreateChangeList(ctx context.Context, changeList []*petition_entity.PetitionChange) error
}

type iPetitionWatcherRepo interface {
	UpsertWatchers(ctx context.Context, petition *petition_entity.Petition) error
}

type iPetitionApproverRepo interface {
	UpsertApprovers(ctx context.Context, petition *petition_entity.Petition) error
}

type iShiftDayRepo interface {
	FindByOperatorDates(ctx context.Context, employeeID, typeID int, dates []time.Time) ([]*schedule_entity.ScheduleShiftDay, error)
	FindRealShiftDays(ctx context.Context, beginAt, endAt time.Time, projectIDs, employeeIDs, projectGroupIDs, locationIDs []int, ignoreFiredEmployee bool) ([]schedule_entity.ScheduleShiftDay, error)
	GetSiblings(ctx context.Context, day schedule_entity.ScheduleShiftDay) ([]schedule_entity.ScheduleShiftDay, error)
	Store(ctx context.Context, day schedule_entity.ScheduleShiftDay) error
}

type iShiftRepo interface {
	StorePetitionV2(ctx context.Context, shift *schedule_entity.ScheduleShift) (*schedule_entity.ScheduleShift, error)
}

type iTKTemplateService interface {
	CheckPetition(ctx context.Context, req *tk_template_service.CheckRequest) ([]*tk_template_service.Violation, error)
}

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}

type iPetitionUC interface {
	Transition(ctx context.Context, transitionPetition petition_usecase.IPetitionTransition, reqData *petition_dto.TransitionRequest) error
}
