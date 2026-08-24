package types

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDate_MarshalJSON(t *testing.T) {

	tests := []struct {
		name string
		date Date
		want []byte
	}{
		{
			name: "Empty date",
			date: Date(time.Time{}),
			want: []byte("null"),
		},
		{
			name: "Only Date",
			date: Date(time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC)),
			// JSON строка: обернута в кавычки
			want: []byte(`"10.01.2025"`),
		},
		{
			name: "Date With Time",
			date: Date(time.Date(2025, time.January, 15, 5, 20, 30, 100, time.UTC)),
			// JSON строка: обернута в кавычки
			want: []byte(`"15.01.2025"`),
		},
	}
	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			data, err := tt.date.MarshalJSON()

			require.NoError(t, err)
			assert.Equal(t, tt.want, data)
		})
	}
}

func TestDate_UnmarshalJSON(t *testing.T) {

	tests := []struct {
		name    string
		data    []byte
		want    *Date
		wantErr bool
	}{
		{
			name: "Empty Date",
			// JSON строка: обернута в кавычки
			data: []byte(`""`),
			want: new(Date),
		},
		{
			name: "Null Date",
			data: []byte("null"),
			want: nil,
		},
		{
			name: "Only Date",
			data: []byte(`"10.01.2025"`),
			want: new(Date(time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC))),
		},
		{
			name:    "Error Date Format",
			data:    []byte(`"/10.01.2025/"`),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			var data *Date
			err := json.Unmarshal(tt.data, &data)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, data)

		})
	}
}

func TestToTimeTime(t *testing.T) {

	tests := []struct {
		name  string
		dates []Date
		want  []time.Time
	}{
		{
			name:  "Empty Dates",
			dates: []Date{},
			want:  nil,
		},
		{
			name: "Not Empty Dates",
			dates: []Date{
				Date(time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC)),
				Date(time.Date(2025, time.January, 15, 0, 0, 0, 0, time.UTC)),
			},
			want: []time.Time{
				time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC),
				time.Date(2025, time.January, 15, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := ToTimeTime(tt.dates)
			assert.Equal(t, tt.want, result)

		})
	}
}
