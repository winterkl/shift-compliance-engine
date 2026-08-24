package paginate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {

	tests := []struct {
		name      string
		page      int
		limit     int
		wantPage  int
		wantLimit int
	}{
		{
			name:      "Zero page and limit use defaults",
			page:      0,
			limit:     0,
			wantPage:  defaultPage,
			wantLimit: defaultLimit,
		},
		{
			name:      "Negative page uses default",
			page:      -1,
			limit:     0,
			wantPage:  defaultPage,
			wantLimit: defaultLimit,
		},
		{
			name:      "Negative limit uses default",
			page:      0,
			limit:     -5,
			wantPage:  defaultPage,
			wantLimit: defaultLimit,
		},
		{
			name:      "Custom page and limit",
			page:      3,
			limit:     50,
			wantPage:  3,
			wantLimit: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			p := New(tt.page, tt.limit)

			assert.Equal(t, tt.wantPage, p.Page)
			assert.Equal(t, tt.wantLimit, p.Limit)
		})
	}
}

func TestPaginate(t *testing.T) {

	tests := []struct {
		name       string
		pagination *Pagination
		data       []int
		wantData   []int
		wantTotal  int
	}{
		{
			name:       "Nil pagination returns all data",
			pagination: nil,
			data:       []int{1, 2, 3, 4, 5},
			wantData:   []int{1, 2, 3, 4, 5},
		},
		{
			name: "Page 1 limit 3 of 5 elements",
			pagination: &Pagination{
				Page:  1,
				Limit: 3,
			},
			data:      []int{1, 2, 3, 4, 5},
			wantData:  []int{1, 2, 3},
			wantTotal: 2,
		},
		{
			name: "Page 2 limit 3 of 5 elements",
			pagination: &Pagination{
				Page:  2,
				Limit: 3,
			},
			data:      []int{1, 2, 3, 4, 5},
			wantData:  []int{4, 5},
			wantTotal: 2,
		},
		{
			name: "Page beyond total returns empty",
			pagination: &Pagination{
				Page:  5,
				Limit: 3,
			},
			data:      []int{1, 2, 3, 4, 5},
			wantData:  []int{},
			wantTotal: 2,
		},
		{
			name: "Exact fit - page 1 limit 5 of 5",
			pagination: &Pagination{
				Page:  1,
				Limit: 5,
			},
			data:      []int{1, 2, 3, 4, 5},
			wantData:  []int{1, 2, 3, 4, 5},
			wantTotal: 1,
		},
		{
			name: "empty data",
			pagination: &Pagination{
				Page:  1,
				Limit: 10,
			},
			data:      []int{},
			wantData:  []int{},
			wantTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Paginate(tt.pagination, tt.data)
			assert.Equal(t, tt.wantData, got)
		})
	}
}

func TestPagination_Validate(t *testing.T) {

	tests := []struct {
		name    string
		p       *Pagination
		wantErr bool
	}{
		{
			name:    "Nil pagination is valid",
			p:       nil,
			wantErr: false,
		},
		{
			name: "Limit exactly at max is valid",
			p: &Pagination{
				Limit: maxLimit,
			},
			wantErr: false,
		},
		{
			name: "limit exceeds max returns error",
			p: &Pagination{
				Limit: maxLimit + 1,
			},
			wantErr: true,
		},
		{
			name: "Zero limit is valid (defaults apply)",
			p: &Pagination{
				Limit: 0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			err := tt.p.Validate()
			if tt.wantErr {
				require.ErrorAs(t, err, new(LimitExceeded))
			} else {
				require.NoError(t, err)
			}
		})
	}
}
