package petition_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"time"

	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
)

type PetitionComment struct {
	bun.BaseModel `bun:"table:petition_comments"`
	ID            int `bun:"id,pk,autoincrement"`
	PetitionID    int
	Petition      *Petition `bun:"rel:belongs-to,join:petition_id=id"`
	AuthorID      int
	Author        *employee_entity.Employee `bun:"rel:belongs-to,join:author_id=id"`
	CreatedAt     time.Time                 `bun:",nullzero"`
	Content       string                    `bun:",nullzero"`
}

func (comment *PetitionComment) Edit(employeeID, employeeRoleID int, content string) error {

	if err := comment.checkAccessControl(employeeID, employeeRoleID); err != nil {
		return &apperrors.PetitionCommentEdit{}
	}
	comment.Content = content

	return nil
}

func (comment *PetitionComment) IsEdit(employeeID, userRoleID int) bool {

	if err := comment.checkAccessControl(employeeID, userRoleID); err != nil {
		return false
	}

	return true
}

func (comment *PetitionComment) checkAccessControl(employeeID, userRoleID int) error {
	if userRoleID == employee_entity.RoleAdmin {
		return nil
	}

	if comment.AuthorID != employeeID {
		return &apperrors.PetitionCommentEdit{}
	}

	return nil
}

func NewPetitionComment(petitionID, authorID int, content string) *PetitionComment {
	return &PetitionComment{
		PetitionID: petitionID,
		AuthorID:   authorID,
		Content:    content,
	}
}
