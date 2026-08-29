package exchange_shift_subscriber

import (
	"context"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"

	petition_entity2 "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/interfaces_mock.go -package=exchange_shift_subscriber_mocks iEmployeeRepo,iPetitionRepo,iNotificationRepository

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}

type iPetitionRepo interface {
	GetExchangeShiftList(
		ctx context.Context,
		reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
		pagination *paginate.Pagination,
	) ([]*petition_exchange_shift_entity.PetitionExchangeShift, error)
	BulkUpdatePetition(ctx context.Context, petitions []*petition_entity2.Petition) error
	CreateCommentList(ctx context.Context, comment []*petition_entity2.PetitionComment) error
	UpdateParticipants(ctx context.Context, participants []*petition_exchange_shift_entity.PetitionExchangeParticipants) error
}

type iNotificationRepository interface {
	Create(ctx context.Context, notification domain.Notification) (domain.Notification, error)
}
