package correction_schedule_subscriber

import (
	"context"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
)

//go:generate mockgen -source=interfaces.go -destination=mocks/interfaces_mock.go -package=correction_schedule_subscriber_mocks iEmployeeRepo,iNotificationRepository

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}

type iNotificationRepository interface {
	Create(ctx context.Context, notification domain.Notification) (domain.Notification, error)
}
