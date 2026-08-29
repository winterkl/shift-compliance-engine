package petition_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

// TransitionRequest :: Модель для перехода в другой статус
type TransitionRequest struct {
	PetitionID      int    // Обязательное поле
	Comment         string // Необязательное поле
	RecipientIDList []int  // Необязательное поле
	TransitionID    petition_models.TransitionID
	User            *domain.UserIdentity // Получаем в контроллере
}

func (dto *TransitionRequest) Validate() error {
	const fieldID = "petition_id"

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

func (dto *TransitionRequest) SetTransitionID(transition petition_models.TransitionID) *TransitionRequest {
	dto.TransitionID = transition
	return dto
}

// AddWatchersRequest :: Модель для добавления наблюдателей к заявке
type AddWatchersRequest struct {
	PetitionID    int                  // Обязательное поле
	WatcherIDList []int                // Обязательное поле
	User          *domain.UserIdentity // Получаем в контроллере
}

func (dto *AddWatchersRequest) Validate() error {
	const (
		fieldID = "petition_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

// AddCommentRequest :: Модель для добавления комментария к заявке
type AddCommentRequest struct {
	PetitionID int                  // Обязательное поле
	Comment    string               // Обязательное поле
	User       *domain.UserIdentity // Получаем в контроллере
}

func (dto *AddCommentRequest) Validate() error {
	const (
		fieldID      = "petition_id"
		fieldComment = "comment"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if dto.Comment == "" {
		isRequiredErr.AddField(fieldComment)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

// EditPerformerRequest :: Модель для изменения планировщика в заявке
type EditPerformerRequest struct {
	PetitionID  int // Обязательное поле
	PerformerID int // Обязательное поле
	Comment     string
	User        *domain.UserIdentity // Получаем в контроллере
}

func (dto *EditPerformerRequest) Validate() error {
	const (
		fieldID          = "petition_id"
		fieldPerformerID = "performer_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if dto.PerformerID == 0 {
		isRequiredErr.AddField(fieldPerformerID)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

// EditShiftRequest :: Модель для изменения смены в заявке
type EditShiftRequest struct {
	PetitionID int                        // Обязательное поле
	Days       []*petition_models.DayItem // Обязательное поле
	User       *domain.UserIdentity       // Получаем в контроллере
}

func (dto *EditShiftRequest) Validate() error {
	const (
		fieldID   = "petition_id"
		fieldDays = "days"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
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

// GetCommentPresetsRequest :: Модель для получения подготовленных комментариев
type GetCommentPresetsRequest struct {
	PetitionID   int // Обязательное поле
	TransitionID int // Обязательное поле
}

func (dto *GetCommentPresetsRequest) Validate() error {
	const (
		fieldID         = "petition_id"
		fieldTransition = "transition_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}
	if dto.TransitionID == 0 {
		isRequiredErr.AddField(fieldTransition)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

// GetPermissionRequest :: Модель для получения разрешённых действий в заявке
type GetPermissionRequest struct {
	PetitionID int                  // Обязательное поле
	User       *domain.UserIdentity // Получаем в контроллере
}

func (dto *GetPermissionRequest) Validate() error {
	const (
		fieldID = "petition_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	// Если не были заданы все обязательные параметры
	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

type GetPermissionResponse struct {
	Transitions map[petition_models.TransitionID]bool
	Actions     map[petition_models.ActionID]bool
}

func NewGetPermissionResponse() *GetPermissionResponse {
	mpTransition := make(map[petition_models.TransitionID]bool, len(petition_models.TransitionIDList))
	for ix := range petition_models.TransitionIDList {
		mpTransition[petition_models.TransitionIDList[ix]] = false
	}

	mpAction := make(map[petition_models.ActionID]bool, len(petition_models.ActionIDList))
	for ix := range petition_models.ActionIDList {
		mpAction[petition_models.ActionIDList[ix]] = false
	}

	return &GetPermissionResponse{
		Transitions: mpTransition,
		Actions:     mpAction,
	}
}

func (dto *GetPermissionResponse) SetTransition(transition petition_models.TransitionID) {
	dto.Transitions[transition] = true
}

func (dto *GetPermissionResponse) SetAction(action petition_models.ActionID) {
	dto.Actions[action] = true
}

func NewAuthorSelectList(petitionList []*petition_entity.Petition) []*domain.SelectItemDTO {
	result := make([]*domain.SelectItemDTO, len(petitionList))

	for ix := range petitionList {
		result[ix] = &domain.SelectItemDTO{
			ID:    petitionList[ix].AuthorID,
			Title: petitionList[ix].Author.Fio,
		}
	}

	return result
}

func NewPerformerSelectList(petitionList []*petition_entity.Petition) []*domain.SelectItemDTO {
	result := make([]*domain.SelectItemDTO, len(petitionList))

	for ix := range petitionList {
		result[ix] = &domain.SelectItemDTO{
			ID:    petitionList[ix].PerformerID,
			Title: petitionList[ix].Performer.Fio,
		}
	}

	return result
}

type RemovePetitionScheduleShiftDayRequest struct {
	PetitionID int
	DayID      int
	User       *domain.UserIdentity
}

func (dto *RemovePetitionScheduleShiftDayRequest) Validate() error {
	const (
		fieldID    = "petition_id"
		fieldDayID = "day_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if dto.DayID == 0 {
		isRequiredErr.AddField(fieldDayID)
	}

	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

type GetCommentListRequest struct {
	PetitionID int
	User       *domain.UserIdentity
}

func (dto *GetCommentListRequest) Validate() error {
	const (
		fieldID = "petition_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.PetitionID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

type GetCommentListResponse struct {
	ID         int    `json:"id"`
	Comment    string `json:"comment"`
	Author     string `json:"author"`
	AuthorRole string `json:"author_role"`
	IsEditable bool   `json:"is_editable"`
	CreatedAt  string `json:"created_at"`
}

func newGetCommentListResponse_Item(comment *petition_entity.PetitionComment, user *domain.UserIdentity) *GetCommentListResponse {
	return &GetCommentListResponse{
		ID:         comment.ID,
		Comment:    comment.Content,
		Author:     comment.Author.Fio,
		AuthorRole: comment.Author.Role.Title,
		IsEditable: comment.IsEdit(user.ID, user.RoleID),
		CreatedAt:  comment.CreatedAt.Format(time_utils.ShortDateTimeLayout),
	}
}

func NewGetCommentListResponse(comment []*petition_entity.PetitionComment, user *domain.UserIdentity) []*GetCommentListResponse {
	result := make([]*GetCommentListResponse, len(comment))

	for ix := range comment {
		result[ix] = newGetCommentListResponse_Item(comment[ix], user)
	}

	return result
}

type EditCommentRequest struct {
	CommentID int
	Comment   string
	User      *domain.UserIdentity
}

func (dto *EditCommentRequest) Validate() error {
	const (
		fieldID      = "comment_id"
		fieldComment = "comment"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.CommentID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if dto.Comment == "" {
		isRequiredErr.AddField(fieldComment)
	}

	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}

type DeleteCommentRequest struct {
	CommentID int
	User      *domain.UserIdentity
}

func (dto *DeleteCommentRequest) Validate() error {
	const (
		fieldID = "comment_id"
	)

	var isRequiredErr apperrors.IsRequiredV2

	if dto.CommentID == 0 {
		isRequiredErr.AddField(fieldID)
	}

	if isRequiredErr.HasError() {
		return &isRequiredErr
	}

	return nil
}
