package petition_dto

import (
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	"github.com/winterkl/shift-compliance-engine/pkg/types"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

func TestTransitionRequest(t *testing.T) {
	t.Run("Validate", func(t *testing.T) {
		assert.NoError(t, (&TransitionRequest{PetitionID: 1}).Validate())
		assert.Error(t, (&TransitionRequest{PetitionID: 0}).Validate())
	})

	t.Run("SetTransitionID", func(t *testing.T) {
		req := &TransitionRequest{PetitionID: 1}
		res := req.SetTransitionID(petition_models.InProgress)

		assert.Equal(t, req, res)
		assert.Equal(t, petition_models.InProgress, req.TransitionID)
	})
}

func TestAddWatchersRequest_Validate(t *testing.T) {
	assert.NoError(t, (&AddWatchersRequest{PetitionID: 1, WatcherIDList: []int{10}}).Validate())
	assert.Error(t, (&AddWatchersRequest{PetitionID: 0}).Validate())
}

func TestAddCommentRequest_Validate(t *testing.T) {
	assert.NoError(t, (&AddCommentRequest{PetitionID: 1, Comment: "test"}).Validate())
	assert.Error(t, (&AddCommentRequest{PetitionID: 0, Comment: "test"}).Validate())
	assert.Error(t, (&AddCommentRequest{PetitionID: 1, Comment: ""}).Validate())
}

func TestEditPerformerRequest_Validate(t *testing.T) {
	assert.NoError(t, (&EditPerformerRequest{PetitionID: 1, PerformerID: 10}).Validate())
	assert.Error(t, (&EditPerformerRequest{PetitionID: 0, PerformerID: 10}).Validate())
	assert.Error(t, (&EditPerformerRequest{PetitionID: 1, PerformerID: 0}).Validate())
}

func TestEditShiftRequest_Validate(t *testing.T) {
	day := &petition_models.DayItem{
		ID:      1,
		Date:    types.Date(time.Now()),
		DayType: 1,
	}

	assert.NoError(t, (&EditShiftRequest{PetitionID: 1, Days: []*petition_models.DayItem{day}}).Validate())
	assert.Error(t, (&EditShiftRequest{PetitionID: 0, Days: []*petition_models.DayItem{day}}).Validate())
	assert.Error(t, (&EditShiftRequest{PetitionID: 1, Days: nil}).Validate())
}

func TestGetCommentPresetsRequest_Validate(t *testing.T) {
	assert.NoError(t, (&GetCommentPresetsRequest{PetitionID: 1, TransitionID: 1}).Validate())
	assert.Error(t, (&GetCommentPresetsRequest{PetitionID: 0, TransitionID: 1}).Validate())
	assert.Error(t, (&GetCommentPresetsRequest{PetitionID: 1, TransitionID: 0}).Validate())
}

func TestGetPermissionRequest_Validate(t *testing.T) {
	assert.NoError(t, (&GetPermissionRequest{PetitionID: 1}).Validate())
	assert.Error(t, (&GetPermissionRequest{PetitionID: 0}).Validate())
}

func TestGetPermissionResponse(t *testing.T) {
	resp := NewGetPermissionResponse()

	assert.False(t, resp.Transitions[petition_models.InProgress])
	assert.False(t, resp.Actions[petition_models.AddComment])

	resp.SetTransition(petition_models.InProgress)
	resp.SetAction(petition_models.AddComment)

	assert.True(t, resp.Transitions[petition_models.InProgress])
	assert.True(t, resp.Actions[petition_models.AddComment])
}

func TestSelectLists(t *testing.T) {
	petitions := []*petition_entity.Petition{
		{
			AuthorID:    10,
			Author:      &employee_entity.Employee{Fio: "Иванов"},
			PerformerID: 20,
			Performer:   &employee_entity.Employee{Fio: "Петров"},
		},
	}

	t.Run("NewAuthorSelectList", func(t *testing.T) {
		res := NewAuthorSelectList(petitions)
		assert.Len(t, res, 1)
		assert.Equal(t, 10, res[0].ID)
		assert.Equal(t, "Иванов", res[0].Title)
	})

	t.Run("NewPerformerSelectList", func(t *testing.T) {
		res := NewPerformerSelectList(petitions)
		assert.Len(t, res, 1)
		assert.Equal(t, 20, res[0].ID)
		assert.Equal(t, "Петров", res[0].Title)
	})
}

func TestRemovePetitionScheduleShiftDayRequest_Validate(t *testing.T) {
	assert.NoError(t, (&RemovePetitionScheduleShiftDayRequest{PetitionID: 1, DayID: 10}).Validate())
	assert.Error(t, (&RemovePetitionScheduleShiftDayRequest{PetitionID: 0, DayID: 10}).Validate())
	assert.Error(t, (&RemovePetitionScheduleShiftDayRequest{PetitionID: 1, DayID: 0}).Validate())
}

func TestGetCommentListRequest_Validate(t *testing.T) {
	assert.NoError(t, (&GetCommentListRequest{PetitionID: 1}).Validate())
	assert.Error(t, (&GetCommentListRequest{PetitionID: 0}).Validate())
}

func TestNewGetCommentListResponse(t *testing.T) {
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
	created := time.Date(2024, time.May, 1, 12, 0, 0, 0, time.UTC)

	comments := []*petition_entity.PetitionComment{
		{
			ID:        1,
			Content:   "Текст комментария",
			AuthorID:  10, // Совпадает с user.ID -> IsEditable = true
			CreatedAt: created,
			Author: &employee_entity.Employee{
				Fio:  "Иванов И.И.",
				Role: employee_entity.EmployeeRole{Title: "Оператор"},
			},
		},
	}

	res := NewGetCommentListResponse(comments, user)

	assert.Len(t, res, 1)
	assert.Equal(t, 1, res[0].ID)
	assert.Equal(t, "Текст комментария", res[0].Comment)
	assert.Equal(t, "Иванов И.И.", res[0].Author)
	assert.Equal(t, "Оператор", res[0].AuthorRole)
	assert.True(t, res[0].IsEditable)
	assert.Equal(t, created.Format(time_utils.ShortDateTimeLayout), res[0].CreatedAt)
}

func TestEditCommentRequest_Validate(t *testing.T) {
	assert.NoError(t, (&EditCommentRequest{CommentID: 1, Comment: "Updated"}).Validate())
	assert.Error(t, (&EditCommentRequest{CommentID: 0, Comment: "Updated"}).Validate())
	assert.Error(t, (&EditCommentRequest{CommentID: 1, Comment: ""}).Validate())
}

func TestDeleteCommentRequest_Validate(t *testing.T) {
	assert.NoError(t, (&DeleteCommentRequest{CommentID: 1}).Validate())
	assert.Error(t, (&DeleteCommentRequest{CommentID: 0}).Validate())
}
