package petition_repo

import (
	"context"

	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
)

type iEmployeeRepo interface {
	Get(ctx context.Context, id int) (employee_entity.Employee, error)
}
