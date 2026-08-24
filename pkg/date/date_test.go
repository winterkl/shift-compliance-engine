package date

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_SecondTo1504Format(t *testing.T) {
	testCases := []struct {
		name     string
		seconds  int
		expected string
	}{
		{
			name:     "#1",
			seconds:  3660,
			expected: "01:01",
		},
		{
			name:     "#2",
			seconds:  -3665,
			expected: "-01:01",
		},
		{
			name:     "#3",
			seconds:  0,
			expected: "00:00",
		},
		{
			name:     "#4",
			seconds:  30,
			expected: "00:01",
		},
		{
			name:     "#5",
			seconds:  29,
			expected: "00:00",
		},
		{
			name:     "#6",
			seconds:  61,
			expected: "00:01",
		},
		{
			name:     "#7",
			seconds:  86400,
			expected: "24:00",
		},
		{
			name:     "#8",
			seconds:  60 + 59,
			expected: "00:02",
		},
		{
			name:     "#9",
			seconds:  60 + 25,
			expected: "00:01",
		},
		{
			name:     "#10",
			seconds:  7200 + 3600,
			expected: "03:00",
		},
		{
			name:     "#11",
			seconds:  5320,
			expected: "01:29",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := SecondTo1504Format(tc.seconds)
			if actual != tc.expected {
				t.Errorf("For seconds = %d, expected = %s, actual = %s", tc.seconds, tc.expected, actual)
			}
		})
	}
}

func TestSecondTo150405Format(t *testing.T) {

	tests := []struct {
		name    string
		seconds int
		want    string
	}{
		{
			name:    "0h 0m 0s",
			seconds: 0,
			want:    "00:00:00",
		},
		{
			name:    "1h 0m 0s",
			seconds: 3600,
			want:    "01:00:00",
		},
		{
			name:    "0h 1m 0s",
			seconds: 60,
			want:    "00:01:00",
		},
		{
			name:    "0h 0m 1s",
			seconds: 1,
			want:    "00:00:01",
		},
		{
			name:    "1h 2m 3s",
			seconds: 3723,
			want:    "01:02:03",
		},
		{
			name:    "Negative 0h 1m 0s",
			seconds: -3600,
			want:    "-01:00:00",
		},
		{
			name:    "Negative 1h 2m 3s",
			seconds: -3723,
			want:    "-01:02:03",
		},
		{
			name:    "24h 0m 00s",
			seconds: 86400,
			want:    "24:00:00",
		},
		{
			name:    "36h 10m 30s",
			seconds: 130230,
			want:    "36:10:30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SecondTo150405Format(tt.seconds)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetWeekDay(t *testing.T) {

	tests := []struct {
		name string
		date time.Time
		want Weekday
	}{
		{
			name: "Monday",
			date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			want: Monday,
		},
		{
			name: "Tuesday",
			date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			want: Tuesday,
		},
		{
			name: "Wednesday",
			date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
			want: Wednesday,
		},
		{
			name: "Thursday",
			date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
			want: Thursday,
		},
		{
			name: "Friday",
			date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
			want: Friday,
		},
		{
			name: "Saturday",
			date: time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			want: Saturday,
		},
		{
			name: "Sunday",
			date: time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC),
			want: Sunday,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetWeekDay(tt.date)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetMonth(t *testing.T) {

	tests := []struct {
		name string
		date time.Time
		want Month
	}{
		{
			name: "January",
			date: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
			want: January,
		},
		{
			name: "June",
			date: time.Date(2024, time.June, 1, 0, 0, 0, 0, time.UTC),
			want: June,
		},
		{
			name: "December",
			date: time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC),
			want: December,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetMonth(tt.date)
			assert.Equal(t, tt.want, got)
		})
	}
}
