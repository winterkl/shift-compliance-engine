package petition_entity

import (
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
)

func TestPetitionComment_Edit(t *testing.T) {
	tests := []struct {
		name           string
		commentAuthor  int
		initialContent string
		employeeID     int
		roleID         int
		newContent     string
		wantErr        error
		wantContent    string
	}{
		{
			name:           "Admin can edit another user's comment",
			commentAuthor:  10,
			initialContent: "Original content",
			employeeID:     20, // Другой пользователь
			roleID:         employee_entity.RoleAdmin,
			newContent:     "Updated by admin",
			wantErr:        nil,
			wantContent:    "Updated by admin",
		},
		{
			name:           "Author can edit their own comment",
			commentAuthor:  10,
			initialContent: "Original content",
			employeeID:     10, // Автор
			roleID:         employee_entity.RoleOp,
			newContent:     "Updated by author",
			wantErr:        nil,
			wantContent:    "Updated by author",
		},
		{
			name:           "Non-author non-admin cannot edit comment and content is not changed",
			commentAuthor:  10,
			initialContent: "Original content",
			employeeID:     20, // Чужой пользователь
			roleID:         employee_entity.RoleOp,
			newContent:     "Malicious update",
			wantErr:        &apperrors.PetitionCommentEdit{},
			wantContent:    "Original content", // Контент должен остаться прежним
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comment := &PetitionComment{
				AuthorID: tt.commentAuthor,
				Content:  tt.initialContent,
			}

			err := comment.Edit(tt.employeeID, tt.roleID, tt.newContent)

			assert.Equal(t, tt.wantErr, err)
			assert.Equal(t, tt.wantContent, comment.Content)
		})
	}
}

func TestPetitionComment_IsEdit(t *testing.T) {
	tests := []struct {
		name          string
		commentAuthor int
		employeeID    int
		roleID        int
		want          bool
	}{
		{
			name:          "Admin can edit foreign comment",
			commentAuthor: 10,
			employeeID:    20,
			roleID:        employee_entity.RoleAdmin,
			want:          true,
		},
		{
			name:          "Author can edit own comment with non-admin role",
			commentAuthor: 10,
			employeeID:    10,
			roleID:        employee_entity.RoleOp,
			want:          true,
		},
		{
			name:          "Non-author with RoleOp cannot edit",
			commentAuthor: 10,
			employeeID:    20,
			roleID:        employee_entity.RoleOp,
			want:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comment := &PetitionComment{
				AuthorID: tt.commentAuthor,
			}

			got := comment.IsEdit(tt.employeeID, tt.roleID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewPetitionComment(t *testing.T) {
	petitionID := 42
	authorID := 100
	content := "Hello, this is a test comment"

	comment := NewPetitionComment(petitionID, authorID, content)

	assert.NotNil(t, comment)
	assert.Equal(t, petitionID, comment.PetitionID)
	assert.Equal(t, authorID, comment.AuthorID)
	assert.Equal(t, content, comment.Content)
}
