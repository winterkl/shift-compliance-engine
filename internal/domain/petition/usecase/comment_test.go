package petition_usecase_test

import (
	"context"
	"errors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	"go.uber.org/mock/gomock"
)

func TestUseCase_GetCommentList(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}

	req := &petition_dto.GetCommentListRequest{
		PetitionID: 1,
		User:       user,
	}

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		comments := []*petition_entity.PetitionComment{
			{
				ID:       100,
				Content:  "Комментарий 1",
				AuthorID: 10,
				Author: &employee_entity.Employee{
					Fio:  "Иванов",
					Role: employee_entity.EmployeeRole{Title: "Оператор"},
				},
			},
		}

		tc.petitionRepoMock.EXPECT().
			GetActiveList(ctx, req.PetitionID).
			Return(comments, nil)

		res, err := tc.GetCommentList(ctx, req)

		assert.NoError(t, err)
		assert.Len(t, res, 1)
		assert.Equal(t, 100, res[0].ID)
		assert.Equal(t, "Комментарий 1", res[0].Comment)
	})

	t.Run("Error_RepoFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetActiveList(ctx, req.PetitionID).
			Return(nil, errors.New("db error"))

		res, err := tc.GetCommentList(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}

func TestUseCase_EditComment(t *testing.T) {
	ctx := context.Background()
	authorUser := &domain.UserIdentity{ID: 10, RoleID: employee_entity.RoleOp}
	foreignUser := &domain.UserIdentity{ID: 99, RoleID: employee_entity.RoleOp}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		invalidReq := &petition_dto.EditCommentRequest{
			CommentID: 0, // Невалидный ID
			Comment:   "Updated text",
			User:      authorUser,
		}

		err := tc.EditComment(ctx, invalidReq)
		assert.Error(t, err)
	})

	t.Run("Error_GetCommentFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.EditCommentRequest{
			CommentID: 1,
			Comment:   "Updated text",
			User:      authorUser,
		}

		tc.petitionRepoMock.EXPECT().
			GetComment(ctx, req.CommentID).
			Return(nil, errors.New("comment not found"))

		err := tc.EditComment(ctx, req)
		assert.Error(t, err)
	})

	t.Run("Error_AccessDenied_DoesNotUpdateRepo", func(t *testing.T) {
		tc := newTestUseCase(t)

		// Пользователь 99 пытается отредактировать комментарий автора 10
		req := &petition_dto.EditCommentRequest{
			CommentID: 1,
			Comment:   "Hacked comment",
			User:      foreignUser,
		}

		commentInDB := &petition_entity.PetitionComment{
			ID:       1,
			AuthorID: 10,
			Content:  "Original text",
		}

		tc.petitionRepoMock.EXPECT().
			GetComment(ctx, req.CommentID).
			Return(commentInDB, nil)

		// Метод UpdateComment и Audit НЕ ДОЛЖНЫ вызываться, так как сущность отклонит Edit
		err := tc.EditComment(ctx, req)

		assert.Error(t, err)
		assert.Equal(t, "Original text", commentInDB.Content) // Контент остался неизменным
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		req := &petition_dto.EditCommentRequest{
			CommentID: 1,
			Comment:   "New edited text",
			User:      authorUser, // Автор совпадает
		}

		commentInDB := &petition_entity.PetitionComment{
			ID:       1,
			AuthorID: 10,
			Content:  "Old text",
		}

		tc.petitionRepoMock.EXPECT().
			GetComment(ctx, req.CommentID).
			Return(commentInDB, nil)

		tc.petitionRepoMock.EXPECT().
			UpdateComment(ctx, commentInDB).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.EditComment(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "New edited text", commentInDB.Content)
	})
}

func TestUseCase_DeleteComment(t *testing.T) {
	ctx := context.Background()
	user := &domain.UserIdentity{ID: 10}

	validReq := &petition_dto.DeleteCommentRequest{
		CommentID: 1,
		User:      user,
	}

	t.Run("Error_ValidationFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		invalidReq := &petition_dto.DeleteCommentRequest{
			CommentID: 0,
			User:      user,
		}

		err := tc.DeleteComment(ctx, invalidReq)
		assert.Error(t, err)
	})

	t.Run("Error_GetCommentFails", func(t *testing.T) {
		tc := newTestUseCase(t)

		tc.petitionRepoMock.EXPECT().
			GetComment(ctx, validReq.CommentID).
			Return(nil, errors.New("not found"))

		err := tc.DeleteComment(ctx, validReq)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestUseCase(t)

		commentInDB := &petition_entity.PetitionComment{
			ID:      1,
			Content: "Text to be deleted",
		}

		tc.petitionRepoMock.EXPECT().
			GetComment(ctx, validReq.CommentID).
			Return(commentInDB, nil)

		tc.petitionRepoMock.EXPECT().
			DeleteComment(ctx, validReq.CommentID).
			Return(nil)

		tc.auditMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(nil)

		err := tc.DeleteComment(ctx, validReq)
		assert.NoError(t, err)
	})
}
