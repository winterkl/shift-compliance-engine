package petition_correction_schedule_dto

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/samber/lo"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	schedule "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type GetInfoCorrectScheduleRequest struct {
	Dates      []time.Time
	EmployeeID int
}

func (dto *GetInfoCorrectScheduleRequest) Validate() error {
	const (
		fieldEmployeeID = "employee_id"
		fieldDates      = "dates"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.EmployeeID == 0 {
		isRequiredErr.AddField(fieldEmployeeID)
	}

	if len(dto.Dates) == 0 {
		isRequiredErr.AddField(fieldDates)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

type GetInfoCorrectScheduleResponse struct {
	ID               int                                         `json:"id"`
	Date             *GetInfoCorrectScheduleResponse_DateItem    `json:"date"`
	DayType          *GetInfoCorrectScheduleResponse_DayTypeItem `json:"day_type"`
	Shifts           []*GetInfoCorrectScheduleResponse_ShiftItem `json:"shifts"`
	PetitionExistUrl string                                      `json:"petition_exist_url"`
}
type GetInfoCorrectScheduleResponse_DateItem struct {
	Day       types.Date `json:"day"`
	DayOfWeek string     `json:"day_of_week"`
}

type GetInfoCorrectScheduleResponse_DayTypeItem struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Color string `json:"color"`
}

type GetInfoCorrectScheduleResponse_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func NewGetInfoCorrectScheduleResponseList(days []*schedule.ScheduleShiftDay, mapExistPetitionsUrl map[time.Time]string) []*GetInfoCorrectScheduleResponse {
	dayItems := make([]*GetInfoCorrectScheduleResponse, len(days))
	for key, day := range days {
		dayItems[key] = NewGetInfoCorrectScheduleResponse(day, mapExistPetitionsUrl[day.Day])
	}
	return dayItems
}

func NewGetInfoCorrectScheduleResponse(day *schedule.ScheduleShiftDay, petitionExistUrl string) *GetInfoCorrectScheduleResponse {
	di := &GetInfoCorrectScheduleResponse{
		ID: day.ID,
		Date: &GetInfoCorrectScheduleResponse_DateItem{
			Day:       types.Date(day.Day),
			DayOfWeek: period.GetDayOfWeekCyrillicTitle(day.Day.Weekday()),
		},
		PetitionExistUrl: petitionExistUrl,
	}
	if day.DayType != nil {
		di.DayType = &GetInfoCorrectScheduleResponse_DayTypeItem{
			ID:    day.DayType.ID,
			Name:  day.DayType.GetName(),
			Title: day.DayType.Title,
			Color: day.DayType.Color,
		}
	}
	for _, ws := range day.WorkShifts {
		di.Shifts = append(di.Shifts, &GetInfoCorrectScheduleResponse_ShiftItem{
			TimeStart: types.ShortTime(ws.GetBeginAsDateTime()),
			TimeEnd:   types.ShortTime(ws.GetEndAsDateTime()),
			Duration:  math.Round(ws.GetDuration()*100) / 100,
		})
	}
	return di
}

type CreateChangeScheduleRequest struct {
	EmployeeID int
	Comment    string
	Days       []*petition_models.DayItem
	User       *domain.UserIdentity // Получаем в контроллере
}

func (dto *CreateChangeScheduleRequest) Validate() error {
	const (
		fieldID   = "employee_id"
		fieldDays = "days"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.EmployeeID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if len(dto.Days) == 0 {
		isRequiredErr.AddField(fieldDays)
	}

	for ix := range dto.Days {
		dto.Days[ix].Validate(isRequiredErr)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

func (dto *CreateChangeScheduleRequest) ToPetitionEntity() *petition_entity.Petition {
	return &petition_entity.Petition{
		AuthorID: dto.User.ID,
		StatusID: petition_entity.StatusCreated,
		TypeID:   petition_entity.TypeChangeSchedule,
	}
}

func (dto *CreateChangeScheduleRequest) ToPetitionCorrectEntity(petitionID int) *petition_correction_schedule_entity.PetitionCorrectionSchedule {
	return &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: petitionID,
		OperatorID: dto.EmployeeID,
	}
}

type CreateSideScheduleRequest struct {
	EmployeeID int
	Comment    string
	Days       []*petition_models.DayItem
	User       *domain.UserIdentity // Получаем в контроллере
}

func (dto *CreateSideScheduleRequest) Validate() error {
	const (
		fieldID   = "employee_id"
		fieldDays = "days"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.EmployeeID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if len(dto.Days) == 0 {
		isRequiredErr.AddField(fieldDays)
	}

	for ix := range dto.Days {
		dto.Days[ix].Validate(isRequiredErr)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

func (dto *CreateSideScheduleRequest) ToPetitionEntity() *petition_entity.Petition {
	return &petition_entity.Petition{
		AuthorID: dto.User.ID,
		StatusID: petition_entity.StatusCreated,
		TypeID:   petition_entity.TypeSideSchedule,
	}
}

func (dto *CreateSideScheduleRequest) ToPetitionCorrectEntity(petitionID int) *petition_correction_schedule_entity.PetitionCorrectionSchedule {
	return &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: petitionID,
		OperatorID: dto.EmployeeID,
	}
}

type GetCorrectionScheduleListRequest struct {
	PetitionBeginAt time.Time
	PetitionEndAt   time.Time
	ScheduleBeginAt time.Time
	ScheduleEndAt   time.Time

	PetitionID          int
	StatusIDList        []petition_entity.StatusID
	ExcludeStatusIDList []petition_entity.StatusID
	TypeIDList          []petition_entity.TypeID
	ProjectIDList       []int
	ProjectGroupIDList  []int
	OperatorIDList      []int
	LocationIDList      []int
	PerformerIDList     []int

	Sorting *domain.Sorting

	User *domain.UserIdentity // Получаем в контроллере
}

func (p *GetCorrectionScheduleListRequest) Validate() error {
	for _, typeID := range p.TypeIDList {
		if _, ok := petition_entity.MpPetitionType[typeID]; !ok {
			return &apperrors.InvalidValue{Field: "Type"}
		}
	}
	return nil
}

func (p *GetCorrectionScheduleListRequest) StartEndOfDay() {
	if !p.PetitionBeginAt.IsZero() {
		p.PetitionBeginAt = time.Date(p.PetitionBeginAt.Year(), p.PetitionBeginAt.Month(), p.PetitionBeginAt.Day(), 00, 00, 00, 0, time.UTC)
	}
	if !p.PetitionEndAt.IsZero() {
		p.PetitionEndAt = time.Date(p.PetitionEndAt.Year(), p.PetitionEndAt.Month(), p.PetitionEndAt.Day(), 23, 59, 59, 0, time.UTC)
	}
	if !p.ScheduleBeginAt.IsZero() {
		p.ScheduleBeginAt = time.Date(p.ScheduleBeginAt.Year(), p.ScheduleBeginAt.Month(), p.ScheduleBeginAt.Day(), 00, 00, 00, 0, time.UTC)
	}
	if !p.ScheduleEndAt.IsZero() {
		p.ScheduleEndAt = time.Date(p.ScheduleEndAt.Year(), p.ScheduleEndAt.Month(), p.ScheduleEndAt.Day(), 23, 59, 59, 0, time.UTC)
	}
}

func (p *GetCorrectionScheduleListRequest) SetRequiredFields() {
	if len(p.TypeIDList) <= 0 {
		p.TypeIDList = []int{petition_entity.TypeChangeSchedule, petition_entity.TypeSideSchedule}
	}
}

type GetCorrectionScheduleListResponse struct {
	ID        int                                       `json:"id"`
	Group     string                                    `json:"group"`
	Project   string                                    `json:"project"`
	Location  string                                    `json:"location"`
	CreatedAt types.DateTimeWithoutSecond               `json:"created_at"`
	Range     string                                    `json:"range"`
	Operator  string                                    `json:"operator"`
	Author    string                                    `json:"author"`
	Performer string                                    `json:"performer"`
	Status    *GetCorrectionScheduleListResponse_Status `json:"status"`
}

type GetCorrectionScheduleListResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

func NewGetCorrectionScheduleListResponse(correctionList []*petition_correction_schedule_entity.PetitionCorrectionSchedule) []*GetCorrectionScheduleListResponse {
	resData := make([]*GetCorrectionScheduleListResponse, len(correctionList))

	for ix := range correctionList {
		petition := correctionList[ix].TakePetition()

		resData[ix] = &GetCorrectionScheduleListResponse{
			ID:        petition.ID,
			Group:     petition.ScheduleShifts[0].Project.GetGroup().Title,
			Project:   petition.ScheduleShifts[0].Project.Title,
			Operator:  correctionList[ix].Operator.Fio,
			Location:  correctionList[ix].Operator.Location.Title,
			CreatedAt: types.DateTimeWithoutSecond(petition.CreatedAt),
			Author:    petition.Author.Fio,
			Status:    newGetCorrectionScheduleListResponse_Status(petition.Status),
			Range:     petition.ScheduleShifts[0].GetRangeTitle(),
		}

		if petition.PerformerID != 0 {
			resData[ix].Performer = petition.Performer.Fio
		}
	}

	return resData
}

func newGetCorrectionScheduleListResponse_Status(status *petition_entity.PetitionStatus) *GetCorrectionScheduleListResponse_Status {
	return &GetCorrectionScheduleListResponse_Status{
		ID:    status.ID,
		Title: status.Title,
		Alias: status.Alias,
	}
}

type GetCorrectionScheduleRequest struct {
	ID   int
	User *domain.UserIdentity
}

func (r *GetCorrectionScheduleRequest) Validate() error {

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

func (r *GetCorrectionScheduleRequest) VerifyUserAccess(ownerID int) error {

	if slices.Contains(employee_entity.ManagementTeamRoles, r.User.RoleID) || ownerID == r.User.ID {
		return nil
	}
	return &apperrors.AccessDenied{}

}

type GetCorrectionScheduleResponse struct {
	ID         int    `json:"id"`
	Project    string `json:"project"`
	ProjectID  int    `json:"project_id"`
	Group      string `json:"group"`
	Location   string `json:"location"`
	Operator   string `json:"operator"`
	OperatorID int    `json:"operator_id"`

	Type    *getCorrectionScheduleResponse_Type   `json:"type"`
	Status  *getCorrectionScheduleResponse_Status `json:"status"`
	Fte     string                                `json:"fte"`
	Content string                                `json:"content"`

	Author    string   `json:"author"`
	Performer string   `json:"performer"`
	Watchers  []string `json:"watchers"`
	Approvers []string `json:"approvers"`

	CreatedAt types.DateTimeWithoutSecond  `json:"created_at"`
	UpdatedAt types.DateTimeWithoutSecond  `json:"updated_at"`
	ClosedAt  *types.DateTimeWithoutSecond `json:"closed_at"`

	Comments []*getCorrectionScheduleResponse_Comment `json:"comments"`
	Changes  []*getCorrectionScheduleResponse_Change  `json:"changes"`

	SchedulePlannedSnapshot []*getCorrectionScheduleResponse_DayItem         `json:"schedule_planned_snapshot"`
	ScheduleChange          []*getCorrectionScheduleResponse_DayItem         `json:"schedule_change"`
	ScheduleSide            []*getCorrectionScheduleResponse_DayItem         `json:"schedule_side"`
	ScheduleReal            map[int][]*getCorrectionScheduleResponse_DayItem `json:"schedule_real"`

	Actions *GetCorrectionScheduleResponse_Permission `json:"permitted"`

	TKViolations []*getCorrectionScheduleResponse_TKViolation `json:"tk_violations"`
}

type getCorrectionScheduleResponse_TKViolation struct {
	Code   string                                           `json:"code"`
	Period *getCorrectionScheduleResponse_TKViolationPeriod `json:"period"`
}

type getCorrectionScheduleResponse_TKViolationPeriod struct {
	Begin time.Time  `json:"begin"`
	End   *time.Time `json:"end"`
}

type getCorrectionScheduleResponse_Type struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

type getCorrectionScheduleResponse_Status struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Alias string `json:"alias"`
}

type getCorrectionScheduleResponse_Comment struct {
	ID         int    `json:"id"`
	Comment    string `json:"comment"`
	Author     string `json:"author"`
	AuthorRole string `json:"author_role"`
	IsEditable bool   `json:"is_editable"`
	CreatedAt  string `json:"created_at"`
}

type getCorrectionScheduleResponse_Change struct {
	ID        int                         `json:"id"`
	Author    string                      `json:"author"`
	Property  string                      `json:"property"`
	CreatedAt types.DateTimeWithoutSecond `json:"created_at"`
	OldValue  string                      `json:"old_value"`
	NewValue  string                      `json:"new_value"`
}

type getCorrectionScheduleResponse_DayItem struct {
	ID      int                                        `json:"id"`
	Date    *getCorrectionScheduleResponse_DateItem    `json:"date"`
	DayType *getCorrectionScheduleResponse_DayTypeItem `json:"day_type"`
	Shifts  []*getCorrectionScheduleResponse_ShiftItem `json:"shifts"`
}

func (m *getCorrectionScheduleResponse_DayItem) GetInterval() string {
	var shiftsInterval []string

	for ix := range m.Shifts {
		shiftsInterval = append(shiftsInterval, m.Shifts[ix].GetInterval())
	}

	return fmt.Sprintf("%s %s", time.Time(m.Date.Day).Format("02.01.06"), strings.Join(shiftsInterval, "\n"))
}

type getCorrectionScheduleResponse_DateItem struct {
	Day       types.Date `json:"day"`
	DayOfWeek string     `json:"day_of_week"`
}

type getCorrectionScheduleResponse_DayTypeItem struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Color string `json:"color"`
}

type getCorrectionScheduleResponse_ShiftItem struct {
	TimeStart types.ShortTime `json:"time_start"`
	TimeEnd   types.ShortTime `json:"time_end"`
	Duration  float64         `json:"duration"`
}

func (m *getCorrectionScheduleResponse_ShiftItem) GetInterval() string {
	return fmt.Sprintf("%s — %s", time.Time(m.TimeStart).Format(time_utils.ShortTimeLayout), time.Time(m.TimeEnd).Format(time_utils.ShortTimeLayout))
}

type GetCorrectionScheduleResponse_Permission struct {
	Transitions map[petition_models.TransitionID]bool
	Actions     map[petition_models.ActionID]bool
}

func NewGetCorrectionScheduleResponse_Permission() *GetCorrectionScheduleResponse_Permission {
	mpTransition := make(map[petition_models.TransitionID]bool, len(petition_models.TransitionIDList))
	for ix := range petition_models.TransitionIDList {
		mpTransition[petition_models.TransitionIDList[ix]] = false
	}

	mpAction := make(map[petition_models.ActionID]bool, len(petition_models.ActionIDList))
	for ix := range petition_models.ActionIDList {
		mpAction[petition_models.ActionIDList[ix]] = false
	}

	return &GetCorrectionScheduleResponse_Permission{
		Transitions: mpTransition,
		Actions:     mpAction,
	}
}

func (dto *GetCorrectionScheduleResponse_Permission) SetTransition(transition petition_models.TransitionID) {
	dto.Transitions[transition] = true
}

func (dto *GetCorrectionScheduleResponse_Permission) SetAction(action petition_models.ActionID) {
	dto.Actions[action] = true
}

func NewGetCorrectionScheduleResponse(
	correction *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	actions *GetCorrectionScheduleResponse_Permission,
	user *domain.UserIdentity,
	realDaysByMonth map[int][]*schedule.ScheduleShiftDay,
	violations []*tk_template_service.Violation) *GetCorrectionScheduleResponse {

	petition := correction.TakePetition()

	dto := &GetCorrectionScheduleResponse{
		ID:         petition.ID,
		Project:    petition.ScheduleShifts[0].Project.Title,
		ProjectID:  petition.ScheduleShifts[0].Project.ID,
		Group:      petition.ScheduleShifts[0].Project.GetGroup().Title,
		Location:   correction.Operator.Location.Title,
		Operator:   correction.Operator.Fio,
		OperatorID: correction.Operator.ID,
		Author:     fmt.Sprintf("%s,%s", petition.Author.Fio, petition.Author.Post.Title),
		Type: &getCorrectionScheduleResponse_Type{
			ID:    petition.Type.ID,
			Alias: petition.Type.Alias,
			Title: petition.Type.Title,
		},
		Status: &getCorrectionScheduleResponse_Status{
			ID:    petition.Status.ID,
			Title: petition.Status.Title,
			Alias: petition.Status.Alias,
		},
		Fte:          correction.Operator.Fte,
		CreatedAt:    types.DateTimeWithoutSecond(petition.CreatedAt),
		UpdatedAt:    types.DateTimeWithoutSecond(petition.UpdatedAt),
		Actions:      actions,
		TKViolations: newGetCorrectionScheduleResponse_TKViolation(violations),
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
		dto.Comments = append(dto.Comments, newGetCorrectionScheduleResponse_Comment(comment, user))
	}

	for _, change := range petition.Changes {
		dto.Changes = append(dto.Changes, newGetCorrectionScheduleResponse_Change(change))
	}

	if len(dto.Changes) > 1 {
		sort.Slice(dto.Changes, func(i, j int) bool {
			return time.Time(dto.Changes[i].CreatedAt).Before(time.Time(dto.Changes[j].CreatedAt))
		})
	}

	for _, ss := range petition.ScheduleShifts {
		if ss.IsPlannedSnapshot() {
			dto.SchedulePlannedSnapshot = newDayItemsFromDays(ss.Days)
		}
		if ss.IsChange() {
			for i, day := range ss.Days {
				if day.DayTypeID != schedule.DayTypeWorkID {
					for ix := range petition.ScheduleShifts {
						for jx := range petition.ScheduleShifts[ix].Days {
							if petition.ScheduleShifts[ix].Days[jx].Day.Equal(day.Day) {
								ss.Days[i].WorkShifts = petition.ScheduleShifts[ix].Days[jx].WorkShifts
							}
						}
					}
				}
			}
			dto.ScheduleChange = newDayItemsFromDays(ss.Days)
		}
		if ss.IsSide() {
			dto.ScheduleSide = newDayItemsFromDays(ss.Days)
		}
	}

	dto.ScheduleReal = make(map[int][]*getCorrectionScheduleResponse_DayItem, len(realDaysByMonth))
	for key := range realDaysByMonth {
		dto.ScheduleReal[key] = newDayItemsFromDays(realDaysByMonth[key])
	}

	if petition.TypeID == petition_entity.TypeSideSchedule {
		dto.SchedulePlannedSnapshot = removeSchedulePlannedSnapshot(dto.SchedulePlannedSnapshot, dto.ScheduleSide)
	}

	if petition.TypeID == petition_entity.TypeChangeSchedule {
		dto.SchedulePlannedSnapshot = removeSchedulePlannedSnapshot(dto.SchedulePlannedSnapshot, dto.ScheduleChange)
	}

	return dto
}

func newGetCorrectionScheduleResponse_TKViolation(violations []*tk_template_service.Violation) []*getCorrectionScheduleResponse_TKViolation {
	list := make([]*getCorrectionScheduleResponse_TKViolation, 0, len(violations))

	for ix := range violations {
		if violations[ix].IsCancel {
			list = append(list, &getCorrectionScheduleResponse_TKViolation{
				Code:   violations[ix].Code,
				Period: (*getCorrectionScheduleResponse_TKViolationPeriod)(violations[ix].Period),
			})
		}
	}

	return list
}

func removeSchedulePlannedSnapshot(plannedSnapshot, dayItem []*getCorrectionScheduleResponse_DayItem) []*getCorrectionScheduleResponse_DayItem {
	if len(dayItem) == 0 {
		return []*getCorrectionScheduleResponse_DayItem{}
	}

	// Создаем мапу существующих дат из dayItem
	mapDayItemExist := lo.SliceToMap(dayItem, func(item *getCorrectionScheduleResponse_DayItem) (types.Date, struct{}) {
		return item.Date.Day, struct{}{}
	})

	// Фильтруем plannedSnapshot, оставляя только элементы с датами из mapDayItemExist
	plannedSnapshot = lo.Filter(plannedSnapshot, func(item *getCorrectionScheduleResponse_DayItem, _ int) bool {
		_, exists := mapDayItemExist[item.Date.Day]
		return exists
	})

	return plannedSnapshot
}

func newGetCorrectionScheduleResponse_Comment(comment *petition_entity.PetitionComment, user *domain.UserIdentity) *getCorrectionScheduleResponse_Comment {
	return &getCorrectionScheduleResponse_Comment{
		ID:         comment.ID,
		Comment:    comment.Content,
		Author:     comment.Author.Fio,
		AuthorRole: comment.Author.Role.Title,
		IsEditable: comment.IsEdit(user.ID, user.RoleID),
		CreatedAt:  comment.CreatedAt.Format(time_utils.ShortDateTimeLayout),
	}
}

func newGetCorrectionScheduleResponse_Change(change *petition_entity.PetitionChange) *getCorrectionScheduleResponse_Change {
	return &getCorrectionScheduleResponse_Change{
		ID:        change.ID,
		Author:    change.Employee.Fio,
		Property:  change.GetPropertyTitle(),
		CreatedAt: types.DateTimeWithoutSecond(change.CreatedAt),
		OldValue:  change.ValueFrom,
		NewValue:  change.ValueTo,
	}
}

func newDayItemsFromDays(days []*schedule.ScheduleShiftDay) []*getCorrectionScheduleResponse_DayItem {
	dayItems := make([]*getCorrectionScheduleResponse_DayItem, len(days))
	for key, day := range days {
		dayItems[key] = newDayItemFromDay(day)
	}
	return dayItems
}

func newDayItemFromDay(day *schedule.ScheduleShiftDay) *getCorrectionScheduleResponse_DayItem {
	di := &getCorrectionScheduleResponse_DayItem{
		ID: day.ID,
		Date: &getCorrectionScheduleResponse_DateItem{
			Day:       types.Date(day.Day),
			DayOfWeek: period.GetDayOfWeekCyrillicTitle(day.Day.Weekday()),
		},
	}
	if day.DayType != nil {
		di.DayType = &getCorrectionScheduleResponse_DayTypeItem{
			ID:    day.DayType.ID,
			Name:  day.DayType.GetName(),
			Title: day.DayType.Title,
			Color: day.DayType.Color,
		}
	}
	for _, ws := range day.WorkShifts {
		di.Shifts = append(di.Shifts, &getCorrectionScheduleResponse_ShiftItem{
			TimeStart: types.ShortTime(ws.GetBeginAsDateTime()),
			TimeEnd:   types.ShortTime(ws.GetEndAsDateTime()),
			Duration:  math.Round(ws.GetDuration()*100) / 100,
		})
	}
	return di
}
