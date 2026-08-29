package petition_usecase

import (
	"context"

	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

func (uc *UseCase) GetCommentList(ctx context.Context, reqData *petition_dto.GetCommentListRequest) ([]*petition_dto.GetCommentListResponse, error) {

	const fnName = "GetCommentList"

	comments, err := uc.petitionRepo.GetActiveList(ctx, reqData.PetitionID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetActiveList", err)
	}

	return petition_dto.NewGetCommentListResponse(comments, reqData.User), nil
}

func (uc *UseCase) EditComment(ctx context.Context, reqData *petition_dto.EditCommentRequest) error {

	const fnName = "EditComment"

	if err := reqData.Validate(); err != nil {
		return err
	}

	commentFrom, err := uc.petitionRepo.GetComment(ctx, reqData.CommentID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetComment", err)
	}
	commentTo := commentFrom
	err = commentTo.Edit(reqData.User.ID, reqData.User.RoleID, reqData.Comment)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "commentTo.Edit", err)
	}

	err = uc.petitionRepo.UpdateComment(ctx, commentTo)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.UpdateComment", err)
	}

	logEvent := petition_audit.NewCommentEditAudit(commentFrom.Content, reqData.Comment, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		_ = error_utils.NewWrapLogError(pkgName, fnName, "audit.Create", err)
	}

	return err
}

func (uc *UseCase) DeleteComment(ctx context.Context, reqData *petition_dto.DeleteCommentRequest) error {

	const fnName = "DeleteComment"

	if err := reqData.Validate(); err != nil {
		return err
	}

	commentFrom, err := uc.petitionRepo.GetComment(ctx, reqData.CommentID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetComment", err)
	}

	err = uc.petitionRepo.DeleteComment(ctx, reqData.CommentID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.DeleteComment", err)
	}

	logEvent := petition_audit.NewCommentDeleteAudit(commentFrom.Content, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		_ = error_utils.NewWrapLogError(pkgName, fnName, "audit.Create", err)
	}

	return nil
}
