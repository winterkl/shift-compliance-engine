package petition_planned_activity_dto

import (
	"sort"
	"strings"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type MessageKey = string

const (
	MessageEmptyEPS      MessageKey = "emptyEPS"
	MessageEmptySchedule MessageKey = "emptySchedule"
	MessageDayType       MessageKey = "notWorkDayType"
	MessageWorkShift     MessageKey = "emptyWorkShift"
	MessageEventExist    MessageKey = "eventExist"
)

type CheckEmployeeSchemeRequest struct {
	Begin          time.Time
	End            time.Time
	EmployeeIDList []int
}

func (p *CheckEmployeeSchemeRequest) SetStartDateToStartDay() time.Time {
	return p.Begin.Truncate(time.Hour * 24)
}

func (p *CheckEmployeeSchemeRequest) SetEndDateToEndDay() time.Time {
	return time.Date(p.End.Year(), p.End.Month(),
		p.End.Day(), 23, 59, 59, 0, time.UTC)
}

func (p *CheckEmployeeSchemeRequest) Validate() error {
	const (
		fieldEmployeeID = "employee_id"
		fieldBegin      = "begin"
		fieldEnd        = "end"
	)
	const (
		multiplicityFive = 5
	)

	if len(p.EmployeeIDList) == 0 {
		return &apperrors.IsRequired{Field: fieldEmployeeID}
	}

	if p.Begin.After(p.End) {
		return &apperrors.BeginAfterEnd{
			Begin: p.Begin,
			End:   p.End,
		}
	}

	if p.End.Day() != p.Begin.Day() {
		return &apperrors.BeyondRange{}
	}

	if p.Begin.IsZero() {
		return &apperrors.IsRequired{Field: fieldBegin}
	}

	if p.End.IsZero() {
		return &apperrors.IsRequired{Field: fieldEnd}
	}

	if p.Begin.Minute()%multiplicityFive != 0 {
		return &apperrors.TimeIsNotMultiple{Time: p.Begin.Format(time_utils.ShortDateTimeLayout), Required: multiplicityFive}
	}

	if p.End.Minute()%multiplicityFive != 0 {
		return &apperrors.TimeIsNotMultiple{Time: p.End.Format(time_utils.ShortDateTimeLayout), Required: multiplicityFive}
	}
	return nil
}

type CheckEmployeeSchemeResponse struct {
	Items []*checkEmployeeSchemeResponse_item `json:"items"`
}

type checkEmployeeSchemeResponse_item struct {
	WarningMessage string         `json:"warning_message"`
	Info           []*MessageInfo `json:"info"`
}

type MessageInfo struct {
	EmployeeID int             `json:"employee_id"`
	Event      string          `json:"event"`
	Begin      types.ShortTime `json:"begin"`
	End        types.ShortTime `json:"end"`
}

func NewCheckEmployeeSchemeResponse(mapWarning map[MessageKey][]*MessageInfo) *CheckEmployeeSchemeResponse {
	list := make([]*checkEmployeeSchemeResponse_item, 0, len(mapWarning))
	for message, info := range mapWarning {
		list = append(list, &checkEmployeeSchemeResponse_item{
			WarningMessage: message,
			Info:           info,
		})
	}
	return &CheckEmployeeSchemeResponse{
		Items: list,
	}
}

type CreatePlannedActivityRequest struct {
	EmployeeIDList []int
	Items          []*CreatePlannedActivityRequest_Item
	User           *domain.UserIdentity
}

type CreatePlannedActivityRequest_Item struct {
	Begin       types.DateTime
	End         types.DateTime
	EventTypeID int
}

func (dto *CreatePlannedActivityRequest) Validate() error {
	const (
		fieldEmployeeID  = "employee_id"
		fieldEventTypeID = "event_type_id"
		fieldBegin       = "begin"
		fieldEnd         = "end"
	)
	const (
		multiplicityFive = 5
	)

	if len(dto.EmployeeIDList) == 0 {
		return &apperrors.IsRequired{Field: fieldEmployeeID}
	}

	for ix := range dto.Items {
		if time.Time(dto.Items[ix].Begin).After(time.Time(dto.Items[ix].End)) {
			return &apperrors.BeginAfterEnd{
				Begin: time.Time(dto.Items[ix].Begin),
				End:   time.Time(dto.Items[ix].End),
			}
		}

		if time.Time(dto.Items[ix].End).Day() != time.Time(dto.Items[ix].Begin).Day() {
			return &apperrors.BeyondRange{}
		}

		if time.Time(dto.Items[ix].Begin).IsZero() {
			return &apperrors.IsRequired{Field: fieldBegin}
		}

		if time.Time(dto.Items[ix].End).IsZero() {
			return &apperrors.IsRequired{Field: fieldEnd}
		}

		if time.Time(dto.Items[ix].Begin).Minute()%multiplicityFive != 0 {
			return &apperrors.TimeIsNotMultiple{Time: dto.Items[ix].Begin.ToString(), Required: multiplicityFive}
		}

		if time.Time(dto.Items[ix].End).Minute()%multiplicityFive != 0 {
			return &apperrors.TimeIsNotMultiple{Time: dto.Items[ix].End.ToString(), Required: multiplicityFive}
		}

		if dto.Items[ix].EventTypeID == 0 {
			return &apperrors.IsRequired{Field: fieldEventTypeID}
		}
	}
	return nil
}

func (dto *CreatePlannedActivityRequest) ToPetitionEntity() *petition_entity.Petition {
	return &petition_entity.Petition{
		AuthorID: dto.User.ID,
		StatusID: petition_entity.StatusCreated,
		TypeID:   petition_entity.TypePlannedActivity,
	}
}

func (dto *CreatePlannedActivityRequest) ToPlannedActivityEntity(petitionID int) *entity.PetitionPlannedActivity {
	employeeList := make([]*employee_entity.Employee, len(dto.EmployeeIDList))
	for ix := range dto.EmployeeIDList {
		employeeList[ix] = &employee_entity.Employee{
			ID: dto.EmployeeIDList[ix],
		}
	}

	eventList := make([]*entity.PetitionPlannedActivityEvent, len(dto.Items))

	for ix := range dto.Items {
		eventList[ix] = &entity.PetitionPlannedActivityEvent{
			Begin:       time.Time(dto.Items[ix].Begin),
			End:         time.Time(dto.Items[ix].End),
			EventTypeID: dto.Items[ix].EventTypeID,
			Employees:   employeeList,
		}
	}

	return &entity.PetitionPlannedActivity{
		PetitionID:            petitionID,
		PlannedActivityEvents: eventList,
	}
}

type GetPlannedActivityListRequest struct {
	Begin           time.Time
	End             time.Time
	PetitionIDList  []int
	StatusIDList    []int
	EventTypeIDList []int
	AuthorIDList    []int
	PerformerIDList []int

	Sorting *domain.Sorting

	User *domain.UserIdentity
}

func (p *GetPlannedActivityListRequest) SetDate() {
	p.Begin = p.Begin.Truncate(time.Hour * 24)
	p.End = time.Date(p.End.Year(), p.End.Month(),
		p.End.Day(), 23, 59, 59, 0, time.UTC)
}

type GetPlannedActivityListResponse struct {
	PetitionID int                                    `json:"petition_id"`
	CreatedAt  types.DateTimeWithoutSecond            `json:"created_at"`
	Dates      string                                 `json:"dates"`
	EventType  string                                 `json:"event_type"`
	Author     string                                 `json:"author"`
	Status     *getPlannedActivityListResponse_Status `json:"status"`
	Performer  string                                 `json:"performer"`
}

type getPlannedActivityListResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

func NewGetPlannedActivityListResponse(paList []*entity.PetitionPlannedActivity) []*GetPlannedActivityListResponse {
	responses := make([]*GetPlannedActivityListResponse, len(paList))

	for ix := range paList {

		eventType, dates := make([]string, len(paList[ix].PlannedActivityEvents)),
			make([]string, len(paList[ix].PlannedActivityEvents))

		for jx := range paList[ix].PlannedActivityEvents {
			eventType[jx] = paList[ix].PlannedActivityEvents[jx].EventType.Title

			dates[jx] = paList[ix].PlannedActivityEvents[jx].Begin.Format("02.01.06")
		}

		petition := paList[ix].TakePetition()

		responses[ix] = &GetPlannedActivityListResponse{
			PetitionID: petition.ID,
			CreatedAt:  types.DateTimeWithoutSecond(petition.CreatedAt),
			Dates:      strings.Join(dates, "/"),
			EventType:  strings.Join(eventType, "/"),
			Author:     petition.Author.Fio,
			Status:     newGetPlannedActivityListResponse_Status(petition.Status),
		}
		if petition.Performer != nil {
			responses[ix].Performer = petition.Performer.Fio
		}
	}

	return responses
}

func newGetPlannedActivityListResponse_Status(status *petition_entity.PetitionStatus) *getPlannedActivityListResponse_Status {
	return &getPlannedActivityListResponse_Status{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type GetPlannedActivityRequest struct {
	PetitionID int
	User       *domain.UserIdentity
}

type GetPlannedActivityResponse struct {
	ID              int                                    `json:"id"`
	Author          string                                 `json:"author"`
	AuthorPost      string                                 `json:"author_post"`
	Performer       string                                 `json:"performer"`
	Watchers        []string                               `json:"watchers"`
	Approvers       []string                               `json:"approvers"`
	Type            *getPlannedActivityResponse_Type       `json:"type"`
	Status          *getPlannedActivityResponse_Status     `json:"status"`
	CreatedAt       types.DateTimeWithoutSecond            `json:"created_at"`
	UpdatedAt       types.DateTimeWithoutSecond            `json:"updated_at"`
	ClosedAt        *types.DateTimeWithoutSecond           `json:"closed_at"`
	Comments        []*getPlannedActivityResponse_Comment  `json:"comments"`
	Changes         []*getPlannedActivityResponse_Change   `json:"changes"`
	PlannedActivity []*getPlannedActivityResponse_Item     `json:"planned_activity"`
	Actions         *GetPlannedActivityResponse_Permission `json:"permitted"`
}

type getPlannedActivityResponse_Type struct {
	ID    int    `json:"id"`
	Alias string `json:"alias"`
	Title string `json:"title"`
}

func newGetPlannedActivityResponse_Type(status *petition_entity.PetitionType) *getPlannedActivityResponse_Type {
	return &getPlannedActivityResponse_Type{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type getPlannedActivityResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

func newGetPlannedActivityResponse_Status(status *petition_entity.PetitionStatus) *getPlannedActivityResponse_Status {
	return &getPlannedActivityResponse_Status{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type GetPlannedActivityResponse_Permission struct {
	Transitions map[petition_models.TransitionID]bool
	Actions     map[petition_models.ActionID]bool
}

func NewGetPlannedActivityResponse_Permission() *GetPlannedActivityResponse_Permission {
	mpTransition := make(map[petition_models.TransitionID]bool, len(petition_models.TransitionIDList))
	for ix := range petition_models.TransitionIDList {
		mpTransition[petition_models.TransitionIDList[ix]] = false
	}

	mpAction := make(map[petition_models.ActionID]bool, len(petition_models.ActionIDList))
	for ix := range petition_models.ActionIDList {
		mpAction[petition_models.ActionIDList[ix]] = false
	}

	return &GetPlannedActivityResponse_Permission{
		Transitions: mpTransition,
		Actions:     mpAction,
	}
}

func (dto *GetPlannedActivityResponse_Permission) SetTransition(transition petition_models.TransitionID) {
	dto.Transitions[transition] = true
}

func (dto *GetPlannedActivityResponse_Permission) SetAction(action petition_models.ActionID) {
	dto.Actions[action] = true
}

type getPlannedActivityResponse_Comment struct {
	ID         int    `json:"id"`
	Comment    string `json:"comment"`
	Author     string `json:"author"`
	AuthorRole string `json:"author_role"`
	IsEditable bool   `json:"is_editable"`
	CreatedAt  string `json:"created_at"`
}

type getPlannedActivityResponse_Change struct {
	ID        int                         `json:"id"`
	Author    string                      `json:"author"`
	Property  string                      `json:"property"`
	CreatedAt types.DateTimeWithoutSecond `json:"created_at"`
	OldValue  string                      `json:"old_value"`
	NewValue  string                      `json:"new_value"`
}

func newGetPlannedActivityResponse_Comment(comment *petition_entity.PetitionComment, user *domain.UserIdentity) *getPlannedActivityResponse_Comment {
	return &getPlannedActivityResponse_Comment{
		ID:         comment.ID,
		Comment:    comment.Content,
		Author:     comment.Author.Fio,
		AuthorRole: comment.Author.Role.Title,
		IsEditable: comment.IsEdit(user.ID, user.RoleID),
		CreatedAt:  comment.CreatedAt.Format(time_utils.ShortDateTimeLayout),
	}
}

func newGetPlannedActivityResponse_Change(change *petition_entity.PetitionChange) *getPlannedActivityResponse_Change {
	return &getPlannedActivityResponse_Change{
		ID:        change.ID,
		Author:    change.Employee.Fio,
		Property:  change.GetPropertyTitle(),
		CreatedAt: types.DateTimeWithoutSecond(change.CreatedAt),
		OldValue:  change.ValueFrom,
		NewValue:  change.ValueTo,
	}
}

type getPlannedActivityResponse_Item struct {
	ID             int                         `json:"id"`
	Employee       string                      `json:"employee"`
	EmployeeID     int                         `json:"employee_id"`
	Project        string                      `json:"project"`
	WarningMessage []*WarningMessage           `json:"warning_message"`
	EventType      string                      `json:"event_type"`
	Begin          types.DateTimeWithoutSecond `json:"begin"`
	End            types.DateTimeWithoutSecond `json:"end"`
}

type WarningMessage struct {
	EventType string              `json:"event_type"`
	Period    []*domain.PeriodDTO `json:"period"`
}

type WarningMessageData struct {
	Employee struct {
		ID  int
		FIO string
	}
	Project struct {
		ID    int
		Title string
	}
	Messages []*WarningMessage
}

func (w *WarningMessageData) NewWarningMessageData(employee *employee_entity.Employee, project *project_entity.Project, message ...*WarningMessage) {
	var projectData struct {
		ID    int
		Title string
	}
	if project != nil {
		projectData.ID = project.ID
		projectData.Title = project.Title
	}

	w.Employee.ID = employee.ID
	w.Employee.FIO = employee.Fio
	if project != nil {
		w.Project.ID = project.ID
		w.Project.Title = project.Title
	}
	w.Messages = message
}

type PlannedActivityEventData struct {
	WorkShiftEvents    []schedule.ScheduleShiftDayEvent
	EventIDToDelete    []int
	WarningMessageMap  map[string][]*domain.PeriodDTO
	WarningMessageData *WarningMessageData
}

func (p *PlannedActivityEventData) SetWarningMessageData(employee *employee_entity.Employee, project *project_entity.Project) {
	var messages []*WarningMessage

	for eventType, periodMessage := range p.WarningMessageMap {
		messages = append(messages, &WarningMessage{
			EventType: eventType,
			Period:    periodMessage,
		})
	}

	if p.WarningMessageData == nil {
		p.WarningMessageData = &WarningMessageData{}
	}

	p.WarningMessageData.NewWarningMessageData(employee, project, messages...)
}

func NewGetPlannedActivityResponse(
	plannedActivity *entity.PetitionPlannedActivity,
	actions *GetPlannedActivityResponse_Permission,
	user *domain.UserIdentity,
	messagesMap map[int][]*WarningMessageData,
) *GetPlannedActivityResponse {
	petition := plannedActivity.TakePetition()

	dto := &GetPlannedActivityResponse{
		ID:         petition.ID,
		Author:     petition.Author.Fio,
		AuthorPost: petition.Author.Post.Title,
		Type:       newGetPlannedActivityResponse_Type(petition.Type),
		Status:     newGetPlannedActivityResponse_Status(petition.Status),
		CreatedAt:  types.DateTimeWithoutSecond(petition.CreatedAt),
		UpdatedAt:  types.DateTimeWithoutSecond(petition.UpdatedAt),
		Actions:    actions,
	}

	if petition.ClosedAt.IsZero() {
		dto.ClosedAt = nil
	} else {
		dto.ClosedAt = new(types.DateTimeWithoutSecond(petition.ClosedAt))
	}

	if petition.PerformerID > 0 {
		dto.Performer = petition.Performer.Fio
	}

	for _, watcher := range petition.Watchers {
		dto.Watchers = append(dto.Watchers, watcher.Fio)
	}

	for _, approver := range petition.Approvers {
		dto.Approvers = append(dto.Approvers, approver.Fio)
	}

	for _, comment := range petition.Comments {
		dto.Comments = append(dto.Comments, newGetPlannedActivityResponse_Comment(comment, user))
	}

	for _, change := range petition.Changes {
		dto.Changes = append(dto.Changes, newGetPlannedActivityResponse_Change(change))
	}

	for _, event := range plannedActivity.PlannedActivityEvents {
		for activityEventID, massages := range messagesMap {
			if event.ID == activityEventID {
				dto.PlannedActivity = append(dto.PlannedActivity, newItemPlannedActivityResponse(event, massages)...)
			}
		}
	}

	sort.Slice(dto.PlannedActivity, func(i, j int) bool {
		return time.Time(dto.PlannedActivity[i].Begin).Before(time.Time(dto.PlannedActivity[j].Begin))
	})

	return dto
}

func newItemPlannedActivityResponse(event *entity.PetitionPlannedActivityEvent, messages []*WarningMessageData) []*getPlannedActivityResponse_Item {
	responses := make([]*getPlannedActivityResponse_Item, 0)
	for ix := range event.Employees {
		for _, message := range messages {
			if event.Employees[ix].ID == message.Employee.ID {
				responses = append(responses, &getPlannedActivityResponse_Item{
					ID:             event.ID,
					Employee:       event.Employees[ix].Fio,
					EmployeeID:     event.Employees[ix].ID,
					EventType:      event.EventType.Title,
					Project:        message.Project.Title,
					WarningMessage: message.Messages,
					Begin:          types.DateTimeWithoutSecond(event.Begin),
					End:            types.DateTimeWithoutSecond(event.End),
				})
			}
		}
	}

	return responses
}

type DeletePlannedActivityRequest struct {
	EventID    int
	EmployeeID int
}
