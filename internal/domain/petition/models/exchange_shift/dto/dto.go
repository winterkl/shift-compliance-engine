package petition_exchange_shift_dto

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
	slice_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/slice"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type GetExchangeShiftInfoRequest struct {
	Date       time.Time
	EmployeeID int
	User       *domain.UserIdentity
}

func (dto *GetExchangeShiftInfoRequest) Validate() error {
	const (
		fieldDay        = "date"
		fieldEmployeeID = "employee_id"
	)

	if dto.Date.IsZero() {
		return &apperrors.IsRequired{
			Field: fieldDay,
		}
	}

	if dto.EmployeeID <= 0 {
		return &apperrors.InvalidValue{
			Field: fieldEmployeeID,
		}
	}

	return nil
}

type GetExchangeShiftInfoResponse struct {
	Limit              *int                             `json:"limit"`
	ReservedLimit      *int                             `json:"reserved_limit"`
	PetitionExistUrl   string                           `json:"petition_exist_url"`
	ScheduleShiftDayID int                              `json:"schedule_shift_day_id"`
	Date               *getInfoExchangeResponse_Date    `json:"date"`
	DayType            *getInfoExchangeResponse_DayType `json:"day_type"`
	Shifts             []*getInfoExchangeResponse_Shift `json:"shifts"`
}

func NewGetInfoExchangeResponse(limit, reservedLimit *int,
	day *schedule_entity.ScheduleShiftDay, petitionExistUrl string) *GetExchangeShiftInfoResponse {

	di := &GetExchangeShiftInfoResponse{
		Limit:              limit,
		ReservedLimit:      reservedLimit,
		ScheduleShiftDayID: day.ID,
		Date: &getInfoExchangeResponse_Date{
			Day:       types.Date(day.Day),
			DayOfWeek: period.GetDayOfWeekCyrillicTitle(day.Day.Weekday()),
		},
		PetitionExistUrl: petitionExistUrl,
	}
	if day.DayType != nil {
		di.DayType = &getInfoExchangeResponse_DayType{
			ID:    day.DayType.ID,
			Name:  day.DayType.GetName(),
			Title: day.DayType.Title,
			Color: day.DayType.Color,
		}
	}
	for _, ws := range day.WorkShifts {
		di.Shifts = append(di.Shifts, &getInfoExchangeResponse_Shift{
			TimeStart: types.ShortTime(ws.GetBeginAsDateTime()),
			TimeEnd:   types.ShortTime(ws.GetEndAsDateTime()),
			Duration:  math.Round(ws.GetDuration()*100) / 100,
		})
	}
	return di
}

type getInfoExchangeResponse_Date struct {
	Day       types.Date `json:"day"`
	DayOfWeek string     `json:"day_of_week"`
}

type getInfoExchangeResponse_DayType struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Color string `json:"color"`
}

type getInfoExchangeResponse_Shift struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

type CreateExchangeShiftRequest struct {
	EmployeeID  int
	Comment     string
	ExchangeDay *petition_models.DayItem
	User        *domain.UserIdentity
}

func (dto *CreateExchangeShiftRequest) Validate() error {
	const (
		fieldEmployeeID  = "employee_id"
		fieldExchangeDay = "exchange_day"
		fieldComment     = "comment"
	)

	if dto.EmployeeID == 0 {
		return &apperrors.IsRequired{
			Field: fieldEmployeeID,
		}
	}

	if dto.ExchangeDay == nil {
		return &apperrors.IsRequired{
			Field: fieldExchangeDay,
		}
	}

	if dto.Comment == "" {
		return &apperrors.IsRequired{
			Field: fieldComment,
		}
	}

	return nil
}

func (dto *CreateExchangeShiftRequest) ToPetitionEntity() *petition_entity.Petition {
	return &petition_entity.Petition{
		AuthorID: dto.User.ID,
		StatusID: petition_entity.StatusWaitingExchange,
		TypeID:   petition_entity.TypeExchangeShift,
	}
}

func (dto *CreateExchangeShiftRequest) ToPetitionExchangeEntity(petitionID int) *petition_exchange_shift_entity.PetitionExchangeShift {
	return &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID: petitionID,
		OperatorID: dto.EmployeeID,
	}
}

type GetExistPetitionRequest struct {
	ScheduleShiftDayID int
	EmployeeID         int
}

func (dto *GetExistPetitionRequest) Validate() error {
	const (
		fieldScheduleShiftDayID = "schedule_shift_day_id"
		fieldEmployeeID         = "employee_id"
	)

	if dto.ScheduleShiftDayID <= 0 {
		return &apperrors.InvalidValue{
			Field: fieldScheduleShiftDayID,
		}
	}

	if dto.EmployeeID <= 0 {
		return &apperrors.InvalidValue{
			Field: fieldEmployeeID,
		}
	}

	return nil
}

type GetExistPetitionResponse struct {
	TypeID int                              `json:"type_id"`
	Items  []*getExistPetitionResponse_Item `json:"items"`
}

type getExistPetitionResponse_Item struct {
	PetitionID  int                           `json:"petition_id"`
	PetitionURL string                        `json:"petition_url"`
	Day         *getExistPetitionResponse_Day `json:"day"`
}

type getExistPetitionResponse_Day struct {
	ID      int                               `json:"id"`
	Date    *getExistPetitionResponse_Date    `json:"date"`
	DayType *getExistPetitionResponse_DayType `json:"day_type"`
}

type getExistPetitionResponse_Date struct {
	Day       types.Date `json:"day"`
	DayOfWeek string     `json:"day_of_week"`
}

type getExistPetitionResponse_DayType struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Color string `json:"color"`
}

func NewGetExistPetitionResponse(
	exchangeShifts []*petition_exchange_shift_entity.PetitionExchangeShift,
	employeeID int,
	date time.Time,
	limit *int,
	clientDomain string) *GetExistPetitionResponse {
	const (
		ExistDayPetition = 1
		LimitExpired     = 2
	)

	if len(exchangeShifts) == 0 {
		if limit != nil && *limit <= 0 {
			return &GetExistPetitionResponse{
				TypeID: LimitExpired,
			}
		}
		return nil
	}

	var items []*getExistPetitionResponse_Item

	for ix := range exchangeShifts {
		petition := exchangeShifts[ix].TakePetition()

		if petition.AuthorID == employeeID {
			ssDay := exchangeShifts[ix].GetAuthorExchangeDay()
			if ssDay == nil {
				continue
			}
			if ssDay.Day == date {
				if !petition.IsClosed() {
					return &GetExistPetitionResponse{
						TypeID: ExistDayPetition,
						Items:  append(items, newGetExistPetitionResponse_Item(exchangeShifts[ix], employeeID, clientDomain)),
					}
				}
			}
		}
		for _, part := range exchangeShifts[ix].ExchangeParticipants {
			if !slices.Contains(petition_exchange_shift_entity.BadExchangeStatuses, part.StatusID) && part.ScheduleShift.EmployeeID == employeeID {
				ssDay := part.ScheduleShift.Days[0]
				if ssDay.Day == date {
					if !petition.IsClosed() {
						return &GetExistPetitionResponse{
							TypeID: ExistDayPetition,
							Items:  append(items, newGetExistPetitionResponse_Item(exchangeShifts[ix], employeeID, clientDomain)),
						}
					}
					break
				}
			}
		}
	}

	if limit != nil && *limit <= 0 {
		for ix := range exchangeShifts {
			if !exchangeShifts[ix].Petition.IsClosed() {
				items = append(items, newGetExistPetitionResponse_Item(exchangeShifts[ix], employeeID, clientDomain))
			}
		}
		return &GetExistPetitionResponse{
			TypeID: LimitExpired,
			Items:  items,
		}
	}

	return nil
}

func newGetExistPetitionResponse_Item(exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift, employeeID int, clientDomain string) *getExistPetitionResponse_Item {
	return &getExistPetitionResponse_Item{
		PetitionID:  exchangeShift.Petition.ID,
		PetitionURL: exchangeShift.GetUrl(clientDomain),
		Day:         newGetExistPetitionResponse_Day(exchangeShift.GetExchangeScheduleShiftDay(employeeID)),
	}
}

func newGetExistPetitionResponse_Day(day *schedule_entity.ScheduleShiftDay) *getExistPetitionResponse_Day {
	di := &getExistPetitionResponse_Day{
		ID: day.ID,
		Date: &getExistPetitionResponse_Date{
			Day:       types.Date(day.Day),
			DayOfWeek: period.GetDayOfWeekCyrillicTitle(day.Day.Weekday()),
		},
	}
	if day.DayType != nil {
		di.DayType = &getExistPetitionResponse_DayType{
			ID:    day.DayType.ID,
			Name:  day.DayType.GetName(),
			Title: day.DayType.Title,
			Color: day.DayType.Color,
		}
	}

	return di
}

type ParticipateRequest struct {
	ID          int
	ExchangeDay *petition_models.DayItem
	User        *domain.UserIdentity
}

type TransitionParticipateRequest struct {
	PetitionID    int
	ParticipantID int
	User          *domain.UserIdentity
}

type ParticipateAction string

const (
	ParticipateActionAccept ParticipateAction = "accept"
	ParticipateActionCancel ParticipateAction = "cancel"
	ParticipateActionRefuse ParticipateAction = "refuse"
)

func (dto *TransitionParticipateRequest) VerifyUserAccess(ownerID, authorID int, action ParticipateAction) error {

	switch action {
	case ParticipateActionCancel:
		// Нельзя отклонять отклики чужих заявок, если не система
		if ownerID != dto.User.ID && dto.User.Login != employee_entity.SystemEmployeeLogin {
			return &apperrors.AccessDenied{}
		}
	case ParticipateActionAccept:
		// Нельзя одобрять чужой отклик, если не автор заявки
		if authorID != dto.User.ID {
			return &apperrors.AccessDenied{}
		}
	case ParticipateActionRefuse:
		// Нельзя отозвать чужой отклик, если не автор заявки
		if authorID != dto.User.ID {
			return &apperrors.AccessDenied{}
		}
	}

	return nil

}

type GetExchangeShiftListRequest struct {
	PetitionBeginAt time.Time
	PetitionEndAt   time.Time
	ScheduleBeginAt time.Time
	ScheduleEndAt   time.Time

	PetitionID               int
	StatusIDList             []petition_entity.StatusID
	ParticipateProjectIDList []int
	ProjectIDList            []int
	ProjectGroupIDList       []int
	AuthorIDList             []int
	LocationIDList           []int
	IsExchangeParticipant    bool

	Sorting *domain.Sorting

	User *domain.UserIdentity // Получаем в контроллере
}

func (dto *GetExchangeShiftListRequest) Validate() error {

	const (
		fieldStatusID = "status_id"
	)

	if len(dto.StatusIDList) > 0 {
		if !slice_utils.ContainsSliceElem(petition_entity.ExchangeStatuses, dto.StatusIDList) {
			return &apperrors.InvalidValue{Field: fieldStatusID}
		}
	}

	return nil
}

func (dto *GetExchangeShiftListRequest) StartEndOfDay() {
	if !dto.PetitionBeginAt.IsZero() {
		dto.PetitionBeginAt = time.Date(dto.PetitionBeginAt.Year(), dto.PetitionBeginAt.Month(), dto.PetitionBeginAt.Day(), 00, 00, 00, 0, time.UTC)
	}
	if !dto.PetitionEndAt.IsZero() {
		dto.PetitionEndAt = time.Date(dto.PetitionEndAt.Year(), dto.PetitionEndAt.Month(), dto.PetitionEndAt.Day(), 23, 59, 59, 0, time.UTC)
	}
	if !dto.ScheduleBeginAt.IsZero() {
		dto.ScheduleBeginAt = time.Date(dto.ScheduleBeginAt.Year(), dto.ScheduleBeginAt.Month(), dto.ScheduleBeginAt.Day(), 00, 00, 00, 0, time.UTC)
	}
	if !dto.ScheduleEndAt.IsZero() {
		dto.ScheduleEndAt = time.Date(dto.ScheduleEndAt.Year(), dto.ScheduleEndAt.Month(), dto.ScheduleEndAt.Day(), 23, 59, 59, 0, time.UTC)
	}
}

type GetExchangeShiftListResponse struct {
	ID        int                                  `json:"id"`
	Project   string                               `json:"project"`
	Location  string                               `json:"location"`
	CreatedAt types.DateTimeWithoutSecond          `json:"created_at"`
	Range     string                               `json:"range"`
	Author    string                               `json:"author"`
	Status    *getExchangeShiftListResponse_Status `json:"status"`
	Performer string                               `json:"performer"`
}

type getExchangeShiftListResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

func NewGetExchangeShiftListResponse(exchangeShiftList []*petition_exchange_shift_entity.PetitionExchangeShift) []*GetExchangeShiftListResponse {
	result := make([]*GetExchangeShiftListResponse, len(exchangeShiftList))
	for ix := range exchangeShiftList {
		authorShift := exchangeShiftList[ix].GetAuthorExchangeShift()
		var project string
		if authorShift != nil {
			project = authorShift.Project.Title
		}

		petition := exchangeShiftList[ix].TakePetition()

		result[ix] = &GetExchangeShiftListResponse{
			ID:        petition.ID,
			Project:   project,
			Location:  exchangeShiftList[ix].Operator.Location.Title,
			CreatedAt: types.DateTimeWithoutSecond(petition.CreatedAt),
			Range:     exchangeShiftList[ix].GetAuthorExchangeDay().GetRangeTitle(),
			Author:    petition.Author.Fio,
			Status:    newGetExchangeShiftListResponse_Status(petition.Status),
		}

		if petition.PerformerID != 0 {
			result[ix].Performer = petition.Performer.Fio
		}
	}

	return result
}

func newGetExchangeShiftListResponse_Status(status *petition_entity.PetitionStatus) *getExchangeShiftListResponse_Status {
	return &getExchangeShiftListResponse_Status{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type GetExchangeShiftRequest struct {
	ID   int
	User *domain.UserIdentity
}

func (r *GetExchangeShiftRequest) Validate() error {

	const (
		fieldID   = "id"
		fieldUser = "user"
	)

	if r.ID == 0 {
		return &apperrors.IsRequired{
			Field: fieldID,
		}
	}

	if r.User == nil {
		return &apperrors.IsRequired{
			Field: fieldUser,
		}

	}
	return nil
}

func (r *GetExchangeShiftRequest) VerifyUserAccess(exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift, projectIDs []int) error {

	// Кому из сотрудников разрешен доступ
	allowEmployeeIDs := []int{exchangeShift.OperatorID}
	for ix := range exchangeShift.ExchangeParticipants {
		allowEmployeeIDs = append(allowEmployeeIDs, exchangeShift.ExchangeParticipants[ix].ScheduleShift.EmployeeID)
	}

	if slices.Contains(employee_entity.ManagementTeamRoles, r.User.RoleID) || slices.Contains(allowEmployeeIDs, r.User.ID) {
		return nil
	}

	authorShift := exchangeShift.GetAuthorExchangeShift()
	if authorShift == nil {
		return nil
	}
	if slices.Contains(projectIDs, authorShift.ProjectID) {
		return nil
	}

	return &apperrors.AccessDenied{}
}

type GetExchangeShiftResponse struct {
	ID                        int                                     `json:"id"`
	Status                    *getExchangeShiftResponse_Status        `json:"status"`
	IsDurationMatch           *bool                                   `json:"is_duration_match"`
	IsPeriodMatch             *bool                                   `json:"is_period_match"`
	Author                    *ExchangeOperatorInfo                   `json:"author"`
	Performer                 string                                  `json:"performer"`
	CreatedAt                 types.DateTimeWithoutSecond             `json:"created_at"`
	UpdatedAt                 types.DateTimeWithoutSecond             `json:"updated_at"`
	Comments                  []*getExchangeShiftResponse_Comment     `json:"comments"`
	Changes                   []*getExchangeShiftResponse_Change      `json:"changes"`
	AuthorShiftExchange       *getExchangeShiftResponse_DayItem       `json:"author_shift_exchange"`
	ParticipantsShiftExchange []*getExchangeShiftResponse_Participant `json:"participants_shift_exchange"`
	Actions                   *GetExchangeShiftResponse_Permission    `json:"permitted"`
}

type getExchangeShiftResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

func newGetExchangeShiftResponse_Status(status *petition_entity.PetitionStatus) *getExchangeShiftResponse_Status {
	return &getExchangeShiftResponse_Status{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type getExchangeShiftResponse_Comment struct {
	ID         int    `json:"id"`
	Comment    string `json:"comment"`
	Author     string `json:"author"`
	AuthorRole string `json:"author_role"`
	IsEditable bool   `json:"is_editable"`
	CreatedAt  string `json:"created_at"`
}

type getExchangeShiftResponse_Change struct {
	ID        int                         `json:"id"`
	Author    string                      `json:"author"`
	Property  string                      `json:"property"`
	CreatedAt types.DateTimeWithoutSecond `json:"created_at"`
	OldValue  string                      `json:"old_value"`
	NewValue  string                      `json:"new_value"`
}

func newGetExchangeShiftResponse_Comment(comment *petition_entity.PetitionComment, user *domain.UserIdentity) *getExchangeShiftResponse_Comment {
	return &getExchangeShiftResponse_Comment{
		ID:         comment.ID,
		Comment:    comment.Content,
		Author:     comment.Author.Fio,
		AuthorRole: comment.Author.Role.Title,
		IsEditable: comment.IsEdit(user.ID, user.RoleID),
		CreatedAt:  comment.CreatedAt.Format(time_utils.ShortDateTimeLayout),
	}
}

func newGetExchangeShiftResponse_Change(change *petition_entity.PetitionChange) *getExchangeShiftResponse_Change {
	return &getExchangeShiftResponse_Change{
		ID:        change.ID,
		Author:    change.Employee.Fio,
		Property:  change.GetPropertyTitle(),
		CreatedAt: types.DateTimeWithoutSecond(change.CreatedAt),
		OldValue:  change.ValueFrom,
		NewValue:  change.ValueTo,
	}
}

type getExchangeShiftResponse_DayItem struct {
	ID      int                                   `json:"id"`
	Date    *getExchangeShiftResponse_DateItem    `json:"date"`
	DayType *getExchangeShiftResponse_DayTypeItem `json:"day_type"`
	Shifts  []*getExchangeShiftResponse_ShiftItem `json:"shifts"`
}

func (m *getExchangeShiftResponse_DayItem) GetInterval() string {
	var shiftsInterval []string

	for ix := range m.Shifts {
		shiftsInterval = append(shiftsInterval, m.Shifts[ix].GetInterval())
	}

	return fmt.Sprintf("%s %s", time.Time(m.Date.Day).Format("02.01.06"), strings.Join(shiftsInterval, "\n"))
}

type getExchangeShiftResponse_DateItem struct {
	Day       types.Date `json:"day"`
	DayOfWeek string     `json:"day_of_week"`
}

type getExchangeShiftResponse_DayTypeItem struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Color string `json:"color"`
}

type getExchangeShiftResponse_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (m *getExchangeShiftResponse_ShiftItem) GetInterval() string {
	return fmt.Sprintf("%s — %s", time.Time(m.TimeStart).Format(time_utils.ShortTimeLayout), time.Time(m.TimeEnd).Format(time_utils.ShortTimeLayout))
}

func newDayItemFromDay(day *schedule_entity.ScheduleShiftDay) *getExchangeShiftResponse_DayItem {
	di := &getExchangeShiftResponse_DayItem{
		ID: day.ID,
		Date: &getExchangeShiftResponse_DateItem{
			Day:       types.Date(day.Day),
			DayOfWeek: period.GetDayOfWeekCyrillicTitle(day.Day.Weekday()),
		},
	}
	if day.DayType != nil {
		di.DayType = &getExchangeShiftResponse_DayTypeItem{
			ID:    day.DayType.ID,
			Name:  day.DayType.GetName(),
			Title: day.DayType.Title,
			Color: day.DayType.Color,
		}
	}
	for _, ws := range day.WorkShifts {
		di.Shifts = append(di.Shifts, &getExchangeShiftResponse_ShiftItem{
			TimeStart: types.ShortTime(ws.GetBeginAsDateTime()),
			TimeEnd:   types.ShortTime(ws.GetEndAsDateTime()),
			Duration:  math.Round(ws.GetDuration()*100) / 100,
		})
	}
	return di
}

type getExchangeShiftResponse_Participant struct {
	ParticipantID int `json:"participant_id"`
	Status        struct {
		ID    int    `json:"id"`
		Alias string `json:"alias"`
	} `json:"status"`
	Operator      *ExchangeOperatorInfo             `json:"operator"`
	ShiftExchange *getExchangeShiftResponse_DayItem `json:"shift_exchange"`
}

func newParticipantsShiftExchangeResponses(
	participants []*petition_exchange_shift_entity.PetitionExchangeParticipants,
	operatorInfo map[int]*ExchangeOperatorInfo) []*getExchangeShiftResponse_Participant {
	items := make([]*getExchangeShiftResponse_Participant, len(participants))

	for ix := range participants {
		items[ix] = &getExchangeShiftResponse_Participant{
			ParticipantID: participants[ix].ID,
			Status: struct {
				ID    int    `json:"id"`
				Alias string `json:"alias"`
			}{
				ID:    participants[ix].StatusID,
				Alias: petition_exchange_shift_entity.MpStatuses[participants[ix].StatusID],
			},
			Operator:      operatorInfo[participants[ix].ScheduleShift.EmployeeID],
			ShiftExchange: newDayItemFromDay(participants[ix].ScheduleShift.Days[0]),
		}
	}

	return items
}

type GetExchangeShiftResponse_Permission struct {
	Transitions map[petition_models.TransitionID]bool
	Actions     map[petition_models.ActionID]bool
}

func NewGetExchangeShiftResponse_Permission() *GetExchangeShiftResponse_Permission {
	mpTransition := make(map[petition_models.TransitionID]bool, len(petition_models.TransitionIDList))
	for ix := range petition_models.TransitionIDList {
		mpTransition[petition_models.TransitionIDList[ix]] = false
	}

	mpAction := make(map[petition_models.ActionID]bool, len(petition_models.ActionIDList))
	for ix := range petition_models.ActionIDList {
		mpAction[petition_models.ActionIDList[ix]] = false
	}

	return &GetExchangeShiftResponse_Permission{
		Transitions: mpTransition,
		Actions:     mpAction,
	}
}

func (dto *GetExchangeShiftResponse_Permission) SetTransition(transition petition_models.TransitionID) {
	dto.Transitions[transition] = true
}

func (dto *GetExchangeShiftResponse_Permission) SetAction(action petition_models.ActionID) {
	dto.Actions[action] = true
}

type ExchangeOperatorInfo struct {
	ID                 int      `json:"id"`
	FIO                string   `json:"fio"`
	Post               string   `json:"post"`
	Location           string   `json:"location"`
	Project            string   `json:"project"`
	ProjectID          int      `json:"project_id"`
	Rate               int      `json:"rate"`
	TotalHours         float64  `json:"total_hours"`
	ExchangeTotalHours *float64 `json:"exchange_total_hours"`
}

func NewExchangeOperatorInfo(
	employee *employee_entity.Employee,
	project *project_entity.Project,
	productRate int,
	totalHours float64,
	exchangeTotalHours *float64) *ExchangeOperatorInfo {
	fte, _ := strconv.ParseFloat(employee.Fte, 64)
	rate := float64(productRate) * fte
	return &ExchangeOperatorInfo{
		ID:                 employee.ID,
		FIO:                employee.Fio,
		Post:               employee.Post.Title,
		Location:           employee.Location.Title,
		Project:            project.Title,
		ProjectID:          project.ID,
		Rate:               int(rate),
		TotalHours:         totalHours,
		ExchangeTotalHours: exchangeTotalHours,
	}
}

func NewGetExchangeShiftResponse(
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift,
	user *domain.UserIdentity,
	actions *GetExchangeShiftResponse_Permission,
	operatorInfo map[int]*ExchangeOperatorInfo,
) *GetExchangeShiftResponse {

	petition := exchangeShift.TakePetition()

	data := &GetExchangeShiftResponse{
		ID:                        petition.ID,
		Status:                    newGetExchangeShiftResponse_Status(petition.Status),
		IsDurationMatch:           exchangeShift.IsDurationMatch(),
		IsPeriodMatch:             exchangeShift.IsPeriodMatch(),
		Author:                    operatorInfo[petition.AuthorID],
		CreatedAt:                 types.DateTimeWithoutSecond(petition.CreatedAt),
		UpdatedAt:                 types.DateTimeWithoutSecond(petition.UpdatedAt),
		Actions:                   actions,
		AuthorShiftExchange:       newDayItemFromDay(exchangeShift.GetAuthorExchangeDay()),
		ParticipantsShiftExchange: newParticipantsShiftExchangeResponses(exchangeShift.ExchangeParticipants, operatorInfo),
	}

	if petition.PerformerID > 0 {
		data.Performer = petition.Performer.Fio
	}

	for _, comment := range petition.Comments {
		data.Comments = append(data.Comments, newGetExchangeShiftResponse_Comment(comment, user))
	}

	for _, change := range petition.Changes {
		data.Changes = append(data.Changes, newGetExchangeShiftResponse_Change(change))
	}

	sort.Slice(data.ParticipantsShiftExchange, func(i, j int) bool {
		return time.Time(data.ParticipantsShiftExchange[i].ShiftExchange.Date.Day).
			Before(time.Time(data.ParticipantsShiftExchange[j].ShiftExchange.Date.Day))
	})

	if len(data.Changes) > 1 {
		sort.Slice(data.Changes, func(i, j int) bool {
			return time.Time(data.Changes[i].CreatedAt).Before(time.Time(data.Changes[j].CreatedAt))
		})
	}

	return data
}
