package entity

import (
	"strconv"
	"time"
)

const (
	RoleOp    = 1
	RoleSv    = 2
	RoleRg    = 3
	RolePlan  = 4
	RoleAdmin = 5

	SystemEmployeeLogin = "system"

	WorkStatus      = 2
	DismissedStatus = 4
)

var ManagementTeamRoles = []int{
	RoleSv,
	RoleRg,
	RolePlan,
	RoleAdmin,
}

var AllRoles = []int{
	RoleOp,
	RoleSv,
	RoleRg,
	RolePlan,
	RoleAdmin,
}

type EmployeeRole struct {
	ID    int `bun:"id,pk"`
	Name  string
	Title string
}

func (r EmployeeRole) IsAdmin() bool { return r.ID == RoleAdmin }
func (r EmployeeRole) IsPlan() bool  { return r.ID == RolePlan }
func (r EmployeeRole) IsRg() bool    { return r.ID == RoleRg }
func (r EmployeeRole) IsSv() bool    { return r.ID == RoleSv }
func (r EmployeeRole) IsOp() bool    { return r.ID == RoleOp }

type EmployeePost struct {
	ID    int    `bun:"id,pk,autoincrement"`
	ExtID string `bun:",nullzero"`
	Title string
}

type EmployeeLocation struct {
	ID       int    `bun:"id,pk,autoincrement"`
	ExtID    string `bun:",nullzero"`
	Title    string
	Timezone int
}

type EmployeeLimitExchange struct {
	ID         int `bun:"id,pk,autoincrement"`
	OperatorID int
	Month      int
	Value      *int
}

type Employee struct {
	ID             int `bun:"id,pk,autoincrement"`
	Login          string
	Fio            string
	Phone          string    `bun:",nullzero"`
	Email          string    `bun:",nullzero"`
	Fte            string    `bun:",nullzero"`
	EmploymentDate time.Time `bun:",nullzero"`
	LocationID     int
	Location       EmployeeLocation `bun:"rel:belongs-to,join:location_id=id"`
	PostID         int
	Post           EmployeePost `bun:"rel:belongs-to,join:post_id=id"`
	StatusID       int
	RoleID         int                      `bun:",nullzero"`
	Role           EmployeeRole             `bun:"rel:belongs-to,join:role_id=id"`
	LimitExchange  []*EmployeeLimitExchange `bun:"rel:has-many,join:id=operator_id"`
	TKTypeID       int                      `bun:",nullzero"`
}

func (e *Employee) GetReservedLimit(month, petitionCount int) (*int, *int) {
	exchangeLimit := e.GetLimitByMonth(month)
	if exchangeLimit != nil {
		limit := exchangeLimit.Value
		if limit != nil {
			reservedLimit := *limit - petitionCount
			return limit, &reservedLimit
		}
	}
	return nil, nil
}

func (e *Employee) GetLimitByMonth(month int) *EmployeeLimitExchange {
	for ix := range e.LimitExchange {
		if e.LimitExchange[ix].Month == month {
			return e.LimitExchange[ix]
		}
	}
	return nil
}

func (e *Employee) GetFte() float64 {
	fte, _ := strconv.ParseFloat(e.Fte, 64)
	return fte
}
