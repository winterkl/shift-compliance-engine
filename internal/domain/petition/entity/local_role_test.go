package petition_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLocalRoleList_Contains(t *testing.T) {
	tests := []struct {
		name   string
		roles  LocalRoleList
		target LocalRoleID
		want   bool
	}{
		{
			name:   "Role is present in the list",
			roles:  LocalRoleList{RoleAuthor, RoleApprover, RoleWatcher},
			target: RoleApprover,
			want:   true,
		},
		{
			name:   "Role is not present",
			roles:  LocalRoleList{RoleAuthor, RoleApprover},
			target: RolePerformer,
			want:   false,
		},
		{
			name:   "Empty list returns false",
			roles:  LocalRoleList{},
			target: RoleAuthor,
			want:   false,
		},
		{
			name:   "Nil list returns false",
			roles:  nil,
			target: RoleAuthor,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.roles.Contains(tt.target)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLocalRoleList_ContainsSliceElem(t *testing.T) {
	tests := []struct {
		name     string
		roles    LocalRoleList
		checkIDs []LocalRoleID
		want     bool
	}{
		{
			name:     "One matching role found",
			roles:    LocalRoleList{RoleAuthor, RoleApprover},
			checkIDs: []LocalRoleID{RolePerformer, RoleApprover},
			want:     true,
		},
		{
			name:     "All checked roles are present",
			roles:    LocalRoleList{RoleAuthor, RoleApprover, RolePerformer},
			checkIDs: []LocalRoleID{RoleAuthor, RoleApprover},
			want:     true,
		},
		{
			name:     "None of the checked roles are present",
			roles:    LocalRoleList{RoleAuthor, RoleWatcher},
			checkIDs: []LocalRoleID{RolePerformer, RoleParticipant},
			want:     false,
		},
		{
			name:     "No roles passed as argument",
			roles:    LocalRoleList{RoleAuthor, RoleWatcher},
			checkIDs: []LocalRoleID{},
			want:     false,
		},
		{
			name:     "Empty list returns false",
			roles:    LocalRoleList{},
			checkIDs: []LocalRoleID{RoleAuthor},
			want:     false,
		},
		{
			name:     "Nil list returns false",
			roles:    nil,
			checkIDs: []LocalRoleID{RoleAuthor},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.roles.ContainsSliceElem(tt.checkIDs...)
			assert.Equal(t, tt.want, got)
		})
	}
}
