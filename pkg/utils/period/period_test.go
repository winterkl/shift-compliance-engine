package period

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Вспомогательная функция для создания даты UTC
func newDateUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestValidateMonthNumber(t *testing.T) {
	tests := []struct {
		name  string
		month int
		want  bool
	}{
		{"January (1)", 1, true},
		{"June (6)", 6, true},
		{"December (12)", 12, true},
		{"Zero is invalid", 0, false},
		{"13 is invalid", 13, false},
		{"Negative is invalid", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateMonthNumber(tt.month)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetDaysMonthsFromPeriod(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  map[int]map[int]int
	}{
		{
			name:  "Same Month",
			begin: newDateUTC(2024, time.January, 5),
			end:   newDateUTC(2024, time.January, 15),
			want: map[int]map[int]int{
				2024: {
					1: 11,
				},
			},
		},
		{
			name:  "Two Months",
			begin: newDateUTC(2024, time.January, 20),
			end:   newDateUTC(2024, time.February, 10),
			want: map[int]map[int]int{
				2024: {
					1: 12,
					2: 10,
				},
			},
		},
		{
			name:  "Cross Year",
			begin: newDateUTC(2024, time.November, 15),
			end:   newDateUTC(2025, time.February, 10),
			want: map[int]map[int]int{
				2024: {
					11: 16,
					12: 31,
				},
				2025: {
					1: 31,
					2: 10,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := GetDaysMonthsFromPeriod(tt.begin, tt.end)
			assert.Equal(t, tt.want, actual)
		})
	}
}

func TestGetMinMaxDate(t *testing.T) {

	tests := []struct {
		name    string
		dates   []time.Time
		wantMin time.Time
		wantMax time.Time
	}{
		{
			name: "Basic",
			dates: []time.Time{
				newDateUTC(2024, 3, 15),
				newDateUTC(2024, 1, 5),
				newDateUTC(2024, 6, 20),
				newDateUTC(2024, 2, 10),
			},
			wantMin: newDateUTC(2024, 1, 5),
			wantMax: newDateUTC(2024, 6, 20),
		},
		{
			name: "Single Date",
			dates: []time.Time{
				newDateUTC(2024, 3, 15),
			},
			wantMin: newDateUTC(2024, 3, 15),
			wantMax: newDateUTC(2024, 3, 15),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			minDate, maxDate := GetMinMaxDate(tt.dates)

			assert.Equal(t, tt.wantMin, minDate)
			assert.Equal(t, tt.wantMax, maxDate)
		})
	}
}

func TestGetCyrillicMonthTitle(t *testing.T) {

	tests := []struct {
		month time.Month
		want  string
	}{
		{time.January, "Январь"},
		{time.February, "Февраль"},
		{time.March, "Март"},
		{time.April, "Апрель"},
		{time.May, "Май"},
		{time.June, "Июнь"},
		{time.July, "Июль"},
		{time.August, "Август"},
		{time.September, "Сентябрь"},
		{time.October, "Октябрь"},
		{time.November, "Ноябрь"},
		{time.December, "Декабрь"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := GetMonthCyrillicTitle(tt.month)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetDayOfWeekCyrillicTitle(t *testing.T) {

	tests := []struct {
		day  time.Weekday
		want string
	}{
		{time.Monday, "Понедельник"},
		{time.Tuesday, "Вторник"},
		{time.Wednesday, "Среда"},
		{time.Thursday, "Четверг"},
		{time.Friday, "Пятница"},
		{time.Saturday, "Суббота"},
		{time.Sunday, "Воскресенье"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := GetDayOfWeekCyrillicTitle(tt.day)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetDayOfWeekShortTitle(t *testing.T) {

	tests := []struct {
		day  time.Weekday
		want string
	}{
		{time.Monday, "Пн"},
		{time.Tuesday, "Вт"},
		{time.Wednesday, "Ср"},
		{time.Thursday, "Чт"},
		{time.Friday, "Пт"},
		{time.Saturday, "Сб"},
		{time.Sunday, "Вс"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := GetDayOfWeekShortCyrillicTitle(tt.day)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetDayOfWeeksShortTitle(t *testing.T) {

	got := GetDayOfWeeksShortTitle()

	assert.Len(t, got, 7)

	assert.Equal(t, "Пн", got[time.Monday])
	assert.Equal(t, "Вт", got[time.Tuesday])
	assert.Equal(t, "Ср", got[time.Wednesday])
	assert.Equal(t, "Чт", got[time.Thursday])
	assert.Equal(t, "Пт", got[time.Friday])
	assert.Equal(t, "Сб", got[time.Saturday])
	assert.Equal(t, "Вс", got[time.Sunday])
}

func Test_To5(t *testing.T) {

	tests := []struct {
		name string
		t    time.Time
		want int
	}{
		{
			name: "Midnight 00:00",
			t:    time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
			want: 0,
		},
		{
			name: "01:00",
			t:    time.Date(1970, 1, 1, 1, 0, 0, 0, time.UTC),
			want: 12,
		},
		{
			name: "01:05",
			t:    time.Date(1970, 1, 1, 1, 5, 0, 0, time.UTC),
			want: 13,
		},
		{
			name: "12:00",
			t:    time.Date(1970, 1, 1, 12, 0, 0, 0, time.UTC),
			want: 144,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := To5(tt.t)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_ToTime(t *testing.T) {

	tests := []struct {
		name string
		five int
		want time.Time
	}{
		{
			name: "Zero - midnight",
			five: 0,
			want: time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "1 hour",
			five: 12,
			want: time.Date(1970, 1, 1, 1, 0, 0, 0, time.UTC),
		},
		{
			name: "5 minutes",
			five: 1,
			want: time.Date(1970, 1, 1, 0, 5, 0, 0, time.UTC),
		},
		{
			name: "1 hour 20 minutes",
			five: 16,
			want: time.Date(1970, 1, 1, 1, 20, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToTime(tt.five)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_To5_ToTime(t *testing.T) {

	original := time.Date(1970, time.January, 1, 9, 30, 0, 0, time.UTC)

	five := To5(original)
	recovered := ToTime(five)

	assert.Equal(t, original, recovered)
}

func TestCreatePeriod(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  []time.Time
	}{
		{
			name:  "Basic",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.January, 5),
			want: []time.Time{
				newDateUTC(2024, time.January, 1),
				newDateUTC(2024, time.January, 2),
				newDateUTC(2024, time.January, 3),
				newDateUTC(2024, time.January, 4),
				newDateUTC(2024, time.January, 5),
			},
		},
		{
			name:  "Single Day",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.January, 1),
			want: []time.Time{
				newDateUTC(2024, time.January, 1),
			},
		},
		{
			name:  "Begin After End",
			begin: newDateUTC(2024, time.January, 10),
			end:   newDateUTC(2024, time.January, 5),
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CreatePeriod(tt.begin, tt.end)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestCreateMapPeriod(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  map[int64]time.Time
	}{
		{
			name:  "Basic",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.January, 3),
			want: map[int64]time.Time{
				newDateUTC(2024, time.January, 1).Unix(): newDateUTC(2024, time.January, 1),
				newDateUTC(2024, time.January, 2).Unix(): newDateUTC(2024, time.January, 2),
				newDateUTC(2024, time.January, 3).Unix(): newDateUTC(2024, time.January, 3),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CreateMapPeriod(tt.begin, tt.end)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestSplitPeriod(t *testing.T) {

	tests := []struct {
		name  string
		dates []time.Time
		want  [][]time.Time
	}{
		{
			name:  "Empty",
			dates: []time.Time{},
			want:  nil,
		},
		{
			name: "Contiguous",
			dates: []time.Time{
				newDateUTC(2024, time.January, 1),
				newDateUTC(2024, time.January, 2),
				newDateUTC(2024, time.January, 3),
			},
			want: [][]time.Time{
				{
					newDateUTC(2024, time.January, 1),
					newDateUTC(2024, time.January, 2),
					newDateUTC(2024, time.January, 3),
				},
			},
		},
		{
			name: "With Gap",
			dates: []time.Time{
				newDateUTC(2024, time.January, 1),
				newDateUTC(2024, time.January, 2),
				newDateUTC(2024, time.January, 5),
				newDateUTC(2024, time.January, 6),
			},
			want: [][]time.Time{
				{
					newDateUTC(2024, time.January, 1),
					newDateUTC(2024, time.January, 2),
				},
				{
					newDateUTC(2024, time.January, 5),
					newDateUTC(2024, time.January, 6),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SplitPeriod(tt.dates)
			assert.Equal(t, tt.want, result)
		})
	}

}

func TestIsMonthExtremes(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  bool
	}{
		{
			name:  "First to last day of month",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.January, 31),
			want:  true,
		},
		{
			name:  "First day to last of different month",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.February, 29),
			want:  true,
		},
		{
			name:  "Not starting on first day",
			begin: newDateUTC(2024, time.January, 5),
			end:   newDateUTC(2024, time.January, 31),
			want:  false,
		},
		{
			name:  "Not ending on last day",
			begin: newDateUTC(2024, time.January, 1),
			end:   newDateUTC(2024, time.January, 30),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsMonthExtremes(tt.begin, tt.end)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetIntervalsByRange(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		step  int
		want  []Interval
	}{
		{
			name:  "Basic",
			begin: time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
			step:  30,
			want: []Interval{
				{
					Start: time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
					End:   time.Date(2024, 1, 1, 8, 30, 0, 0, time.UTC),
				},
				{
					Start: time.Date(2024, 1, 1, 8, 30, 0, 0, time.UTC),
					End:   time.Date(2024, 1, 1, 9, 00, 0, 0, time.UTC),
				},
				{
					Start: time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC),
					End:   time.Date(2024, 1, 1, 9, 30, 0, 0, time.UTC),
				},
				{
					Start: time.Date(2024, 1, 1, 9, 30, 0, 0, time.UTC),
					End:   time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetIntervalsByRange(tt.begin, tt.end, tt.step)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSplitByMonth(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  [][2]time.Time
	}{
		{
			name:  "Basic",
			begin: newDateUTC(2024, time.January, 15),
			end:   newDateUTC(2024, time.March, 10),
			want: [][2]time.Time{
				{
					newDateUTC(2024, time.January, 15),
					newDateUTC(2024, time.January, 31),
				},
				{
					newDateUTC(2024, time.February, 1),
					newDateUTC(2024, time.February, 29),
				},
				{
					newDateUTC(2024, time.March, 1),
					newDateUTC(2024, time.March, 10),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitByMonth(tt.begin, tt.end)
			assert.Equal(t, tt.want, got)
		})
	}

}

func TestStartOfMonth(t *testing.T) {

	tests := []struct {
		name string
		date time.Time
		want time.Time
	}{
		{
			name: "Middle of month",
			date: newDateUTC(2024, time.January, 15),
			want: newDateUTC(2024, time.January, 1),
		},
		{
			name: "First day - stays same",
			date: newDateUTC(2024, time.January, 1),
			want: newDateUTC(2024, time.January, 1),
		},
		{
			name: "Last day of month",
			date: newDateUTC(2024, time.January, 31),
			want: newDateUTC(2024, time.January, 1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StartOfMonth(tt.date)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetMonthsBetween(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  []time.Time
	}{
		{
			name:  "Basic",
			begin: newDateUTC(2024, time.January, 15),
			end:   newDateUTC(2024, time.March, 20),
			want: []time.Time{
				newDateUTC(2024, time.January, 1),
				newDateUTC(2024, time.February, 1),
				newDateUTC(2024, time.March, 1),
			},
		},
		{
			name:  "Same Month",
			begin: newDateUTC(2024, time.January, 15),
			end:   newDateUTC(2024, time.January, 20),
			want: []time.Time{
				newDateUTC(2024, time.January, 1),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetMonthsBetween(tt.begin, tt.end)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetFullMonths(t *testing.T) {

	tests := []struct {
		name  string
		begin time.Time
		end   time.Time
		want  []time.Time
	}{
		{
			name:  "Basic",
			begin: newDateUTC(2024, time.January, 15),
			end:   newDateUTC(2024, time.April, 20),
			want: []time.Time{
				newDateUTC(2024, time.February, 1),
				newDateUTC(2024, time.March, 1),
			},
		},
		{
			name:  "Empty",
			begin: newDateUTC(2024, time.January, 15),
			end:   newDateUTC(2024, time.January, 20),
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetFullMonths(tt.begin, tt.end)
			assert.Equal(t, tt.want, got)
		})
	}

}
