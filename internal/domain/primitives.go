package domain

import (
	"slices"
	"time"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

// -----------------------------------------------------------------------------
// User Identity
// -----------------------------------------------------------------------------

type UserIdentity struct {
	ID         int
	Login      string
	FIO        string
	RoleID     int
	LocationID int
}

func (u *UserIdentity) IsOperator() bool {
	return u.RoleID == 1
}

func (u *UserIdentity) HasRole(roles []int) bool {
	return slices.Contains(roles, u.RoleID)
}

// -----------------------------------------------------------------------------
// Audit Log Events
// -----------------------------------------------------------------------------

const (
	ActionCreatePetition           = 48
	ActionTransitionPetition       = 50
	ActionAddWatcher               = 51
	ActionEditPerformer            = 52
	ActionCommentAdd               = 53
	ActionCommentDelete            = 84
	ActionCommentEdit              = 85
	ActionPetitionEditSchedule     = 86
	ActionPetitionDeleteSchedule   = 87
	ActionCreateExchangePetition   = 98
	ActionUpdateEmployeeTKTemplate = 140
	ActionUpdateProjectTKTemplate  = 141
	ActionCreateTKType             = 143
	ActionUpdateTKType             = 144
)

type LogEvent struct {
	bun.BaseModel    `bun:"table:log_events"`
	ID               int `bun:"id,pk,autoincrement"`
	ProjectID        int `bun:",nullzero"`
	EmployeeID       int `bun:",nullzero"`
	PerformerID      int
	ActionID         int
	Description      string
	DeviationComment *string
	CreatedAt        time.Time `bun:"default:now()"`
}

// -----------------------------------------------------------------------------
// Notifications
// -----------------------------------------------------------------------------

const (
	TypePetitionCreated = 1 + iota
	TypePetitionApproved
	TypePetitionDeclined
	TypePetitionBossApproved
	TypePetitionBossDeclined
	TypePetitionFeedbackProvided
	TypePetitionFeedbackWaited
	TypePetitionBossApproveWaited
	TypePetitionPerformerAssigned
	TypePetitionWatcherAdded
	TypePetitionCommentAdded
	TypePlanEventNotify
	TypeShiftPublish
	TypeAcceptedExchangeParticipate
	TypeRefuseExchangeParticipate
	TypeExchangeParticipate
	TypePetitionBossApproveWaitedToAuthor
	TypeEditVacation
	TypeTransitionApproveVacation
	TypeTransitionDeclineVacation
	TypeVacation
	TypeExchangeCancel
)

const (
	StatusCreated = 1 + iota
	StatusRead
)

type ParamsNotification struct {
	Title    string
	Text     string
	Icon     string
	Category string
	Url      string
}

type Notification struct {
	ID         int `bun:"id,pk,autoincrement"`
	EmployeeID int
	CreatedAt  time.Time `bun:",nullzero"`
	UpdatedAt  time.Time `bun:",nullzero"`
	Type       int
	Status     int
	Params     *ParamsNotification `bun:"type:jsonb,nullzero"`
}

func NewNotification(employeeID, notifyType int) Notification {
	return Notification{
		EmployeeID: employeeID,
		Type:       notifyType,
		Status:     StatusCreated,
	}
}

func NewNotificationWithParams(employeeID, notifyType int, params ParamsNotification) Notification {
	notification := NewNotification(employeeID, notifyType)
	notification.Params = &params
	return notification
}

func (n *Notification) GetTitle() string {
	if n.Params != nil && n.Params.Title != "" {
		return n.Params.Title
	}
	return ""
}

func (n *Notification) GetText() string {
	if n.Params != nil && n.Params.Text != "" {
		return n.Params.Text
	}
	return ""
}

func (n *Notification) GetIcon() string {
	if n.Params != nil && n.Params.Icon != "" {
		return n.Params.Icon
	}
	return "info"
}

func (n *Notification) GetCategory() string {
	if n.Params != nil && n.Params.Category != "" {
		return n.Params.Category
	}
	return "default"
}

func (n *Notification) GetUrl() string {
	if n.Params != nil && n.Params.Url != "" {
		return n.Params.Url
	}
	return ""
}

type NotificationListItemResponse struct {
	ID        int            `json:"id"`
	Title     string         `json:"title"`
	Text      string         `json:"text"`
	Icon      string         `json:"icon"`
	Category  string         `json:"category"`
	Url       string         `json:"url"`
	CreatedAt types.DateTime `json:"created_at"`
}

func NewNotificationListItemResponse(n Notification) *NotificationListItemResponse {
	return &NotificationListItemResponse{
		ID:        n.ID,
		Title:     n.GetTitle(),
		Text:      n.GetText(),
		Icon:      n.GetIcon(),
		Category:  n.GetCategory(),
		Url:       n.GetUrl(),
		CreatedAt: types.DateTime(n.CreatedAt),
	}
}
