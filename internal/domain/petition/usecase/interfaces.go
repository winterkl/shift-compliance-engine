package petition_usecase

import (
	"context"
	"github.com/winterkl/shift-compliance-engine/internal/domain"

	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/petition_mock.go -package=petition_mocks iPetitionRepo,IPetitionTransition,IPetitionPermission

type iPetitionRepo interface {
	GetPetition(ctx context.Context, petitionID int) (*petition_entity.Petition, error)
	UpdatePetition(ctx context.Context, petition *petition_entity.Petition) error
	GetPetitionPermission(ctx context.Context, petitionID int) (IPetitionPermission, error)
	GetPerformerSelectList(ctx context.Context, typeID int) ([]*petition_entity.Petition, error)
	GetAuthorSelectList(ctx context.Context, typeID int) ([]*petition_entity.Petition, error)
	RemovePetitionScheduleShiftDay(ctx context.Context, dayID int) error

	iPetitionCommentRepo
	iPetitionChangeRepo
	iPetitionWatcherRepo
	iPetitionApproverRepo
	iPetitionStatusRepo
}

type iPetitionCommentRepo interface {
	CreateComment(ctx context.Context, comment *petition_entity.PetitionComment) error
	GetActiveList(ctx context.Context, petitionID int) ([]*petition_entity.PetitionComment, error)
	GetComment(ctx context.Context, id int) (*petition_entity.PetitionComment, error)
	UpdateComment(ctx context.Context, comment *petition_entity.PetitionComment) error
	DeleteComment(ctx context.Context, commentID int) error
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

type iPetitionStatusRepo interface {
	GetStatusListByIDs(ctx context.Context, ids []int) ([]*petition_entity.PetitionStatus, error)
}

type IPetitionTransition interface {
	TakePetition() *petition_entity.Petition
	CheckTransitionPermission(reqData *petition_dto.TransitionRequest) error
	ExamTransitionPermission(transition petition_models.TransitionID, user *domain.UserIdentity) error
	SetTransitionParam(reqData *petition_dto.TransitionRequest)
}

type IPetitionPermission interface {
	ExamTransitionPermission(transition petition_models.TransitionID, user *domain.UserIdentity) error
	CheckActionPermission(action petition_models.ActionID, user *domain.UserIdentity) error
}
