package petition_entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPetitionChange_GetPropertyTitle(t *testing.T) {
	tests := []struct {
		name       string
		propertyID PropertyID
		want       string
	}{
		{
			name:       "PropertyStatus returns correct title",
			propertyID: PropertyStatus,
			want:       "Статус заявки",
		},
		{
			name:       "PropertyPerformer returns correct title",
			propertyID: PropertyPerformer,
			want:       "Планировщик",
		},
		{
			name:       "PropertyApprovers returns correct title",
			propertyID: PropertyApprovers,
			want:       "Согласующие",
		},
		{
			name:       "PropertyWatchers returns correct title",
			propertyID: PropertyWatchers,
			want:       "Наблюдатели",
		},
		{
			name:       "PropertyParticipants returns correct title",
			propertyID: PropertyParticipants,
			want:       "Статус отклика",
		},
		{
			name:       "Unknown PropertyID returns empty string",
			propertyID: 999,
			want:       "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := &PetitionChange{
				PropertyID: tt.propertyID,
			}

			got := change.GetPropertyTitle()
			assert.Equal(t, tt.want, got)
		})
	}
}
