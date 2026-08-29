package petition_router

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_change_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	petition_planned_activity_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

type IPetitionUseCase interface {
	GetCommentPresets(ctx context.Context, reqData *petition_dto.GetCommentPresetsRequest) ([]string, error)
	GetPermission(ctx context.Context, reqData *petition_dto.GetPermissionRequest) (*petition_dto.GetPermissionResponse, error)
	GetPerformerSelectList(ctx context.Context, typeID int) ([]*domain.SelectItemDTO, error)
	GetAuthorSelectList(ctx context.Context, typeID int) ([]*domain.SelectItemDTO, error)
	RemovePetitionScheduleShiftDay(ctx context.Context, reqData *petition_dto.RemovePetitionScheduleShiftDayRequest) error

	iPetitionComment
	iPetitionStatus
}

type iPetitionStatus interface {
	SelectCorrectionStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error)
	SelectExchangeStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error)
	SelectPlannedStatusList(ctx context.Context) ([]*domain.SelectItemDTO, error)
}

type iPetitionComment interface {
	GetCommentList(ctx context.Context, reqData *petition_dto.GetCommentListRequest) ([]*petition_dto.GetCommentListResponse, error)
	EditComment(ctx context.Context, reqData *petition_dto.EditCommentRequest) error
	DeleteComment(ctx context.Context, reqData *petition_dto.DeleteCommentRequest) error
}

type ICorrectionScheduleUseCase interface {
	GetInfo(
		ctx context.Context,
		reqData *petition_change_schedule_dto.GetInfoCorrectScheduleRequest,
	) ([]*petition_change_schedule_dto.GetInfoCorrectScheduleResponse, error)
	CreateChangeSchedule(ctx context.Context, reqData *petition_change_schedule_dto.CreateChangeScheduleRequest) error
	CreateSideSchedule(ctx context.Context, reqData *petition_change_schedule_dto.CreateSideScheduleRequest) error
	GetCorrectionScheduleList(
		ctx context.Context,
		reqData *petition_change_schedule_dto.GetCorrectionScheduleListRequest,
		pagination *paginate.Pagination,
	) ([]*petition_change_schedule_dto.GetCorrectionScheduleListResponse, error)
	GetCorrectionSchedule(
		ctx context.Context,
		reqData *petition_change_schedule_dto.GetCorrectionScheduleRequest,
	) (*petition_change_schedule_dto.GetCorrectionScheduleResponse, error)

	iCorrectionScheduleTransition
	iCorrectionScheduleAction
}

type iCorrectionScheduleTransition interface {
	InProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	ReturnInProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Delay(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Decline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	WaitFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	ProvideFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	WaitBossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	BossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	BossDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Approve(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	SchedulerDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
}

type iCorrectionScheduleAction interface {
	AddWatchers(ctx context.Context, reqData *petition_dto.AddWatchersRequest) error
	AddComment(ctx context.Context, reqData *petition_dto.AddCommentRequest) error
	EditPerformer(ctx context.Context, reqData *petition_dto.EditPerformerRequest) error
	EditShift(ctx context.Context, reqData *petition_dto.EditShiftRequest) error
}

type IExchangeShiftUseCase interface {
	GetExchangeInfo(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.GetExchangeShiftInfoRequest,
	) (*petition_exchange_shift_dto.GetExchangeShiftInfoResponse, error)
	CreateExchangeShift(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.CreateExchangeShiftRequest,
	) (*domain.IDResponse, error)
	GetExistPetition(
		ctx context.Context,
		cmd *petition_exchange_shift_dto.GetExistPetitionRequest,
	) (*petition_exchange_shift_dto.GetExistPetitionResponse, error)

	GetExchangeShiftList(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
		pagination *paginate.Pagination,
	) ([]*petition_exchange_shift_dto.GetExchangeShiftListResponse, error)
	GetExchangeShift(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.GetExchangeShiftRequest,
	) (*petition_exchange_shift_dto.GetExchangeShiftResponse, error)

	iExchangeShiftTransition
	iExchangeShiftAction
	iExchangeShiftParticipate
}

type iExchangeShiftTransition interface {
	Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Decline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Approve(ctx context.Context, reqData *petition_dto.TransitionRequest) error
}

type iExchangeShiftAction interface {
	AddComment(ctx context.Context, reqData *petition_dto.AddCommentRequest) error
	Participate(ctx context.Context, reqData *petition_exchange_shift_dto.ParticipateRequest) error
}

type iExchangeShiftParticipate interface {
	CancelParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error
	RefuseParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error
	AcceptParticipate(ctx context.Context, reqData *petition_exchange_shift_dto.TransitionParticipateRequest) error
}

type IPlannedActivityUseCase interface {
	CheckEmployeeScheme(
		ctx context.Context,
		reqData *petition_planned_activity_dto.CheckEmployeeSchemeRequest,
	) (*petition_planned_activity_dto.CheckEmployeeSchemeResponse, error)
	CreatePlannedActivity(
		ctx context.Context,
		reqData *petition_planned_activity_dto.CreatePlannedActivityRequest,
	) (int, error)
	GetPlannedActivityList(
		ctx context.Context,
		reqData *petition_planned_activity_dto.GetPlannedActivityListRequest,
		pagination *paginate.Pagination,
	) ([]*petition_planned_activity_dto.GetPlannedActivityListResponse, error)
	GetPlannedActivity(
		ctx context.Context,
		reqData *petition_planned_activity_dto.GetPlannedActivityRequest,
	) (*petition_planned_activity_dto.GetPlannedActivityResponse, error)
	DeletePlannedActivity(
		ctx context.Context,
		reqData *petition_planned_activity_dto.DeletePlannedActivityRequest,
	) error

	iPlannedActivityTransition
	iPlannedActivityAction
}

type iPlannedActivityTransition interface {
	InProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	ReturnInProgress(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Delay(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Cancel(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Decline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	WaitFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	ProvideFeedback(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	WaitBossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	BossApprove(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	BossDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	Approve(ctx context.Context, reqData *petition_dto.TransitionRequest) error
	SchedulerDecline(ctx context.Context, reqData *petition_dto.TransitionRequest) error
}

type iPlannedActivityAction interface {
	AddWatchers(ctx context.Context, reqData *petition_dto.AddWatchersRequest) error
	AddComment(ctx context.Context, reqData *petition_dto.AddCommentRequest) error
	EditPerformer(ctx context.Context, reqData *petition_dto.EditPerformerRequest) error
}
