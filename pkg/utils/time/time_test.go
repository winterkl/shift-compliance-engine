package time_utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoundSecondToNearestMinute(t *testing.T) {
	type args struct {
		seconds int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "#1",
			args: args{
				seconds: 10,
			},
			want: 0,
		},
		{
			name: "#2",
			args: args{
				seconds: 25,
			},
			want: 0,
		},
		{
			name: "#3",
			args: args{
				seconds: 29,
			},
			want: 0,
		},
		{
			name: "#3",
			args: args{
				seconds: 30,
			},
			want: 60,
		},
		{
			name: "#4",
			args: args{
				seconds: 0,
			},
			want: 0,
		},
		{
			name: "#5",
			args: args{
				seconds: 85,
			},
			want: 60,
		},
		{
			name: "#5",
			args: args{
				seconds: 94,
			},
			want: 120,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RoundSecondToNearestMinute(tt.args.seconds); got != tt.want {
				t.Errorf("RoundSecondToNearestMinute() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplitToIntervals(t *testing.T) {
	type args struct {
		sourceDates [2]time.Time
		splitDates  [2]time.Time
	}
	tests := []struct {
		name string
		args args
		want [][]time.Time
	}{
		{
			name: "#1",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
				},
				{
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
				{
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#3",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.March, 10, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.May, 10, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
				},
				{
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 7, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
				},
				{
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
				{

					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.March, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
				},
				{

					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.March, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.March, 3, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		{
			name: "#2",
			args: args{
				sourceDates: [2]time.Time{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				splitDates: [2]time.Time{
					time.Date(2020, time.March, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
				},
			},
			want: [][]time.Time{
				{
					time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
				},
				{
					time.Date(2020, time.April, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 3, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2020, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SplitToIntervals(tt.args.sourceDates, tt.args.splitDates)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestGetIntervalByTime(t *testing.T) {
	testCases := []struct {
		name          string
		inputTime     time.Time
		step          TimeInterval
		expectedBegin time.Time
		expectedEnd   time.Time
	}{
		{
			name:          "DayStep - Не нулевое время",
			inputTime:     time.Date(2023, 10, 27, 10, 30, 0, 0, time.UTC),
			step:          DayStep,
			expectedBegin: time.Date(2023, 10, 27, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2023, 10, 28, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "DayStep - Нулевое время",
			inputTime:     time.Time{},
			step:          DayStep,
			expectedBegin: time.Time{},
			expectedEnd:   time.Time{},
		},
		{
			name:          "WeekStep - Не нулевое время (Пятница)",
			inputTime:     time.Date(2023, 10, 27, 10, 30, 0, 0, time.UTC), // Пятница
			step:          WeekStep,
			expectedBegin: time.Date(2023, 10, 23, 0, 0, 0, 0, time.UTC),  // Понедельник
			expectedEnd:   time.Date(2023, 10, 30, 0, 0, 0, -1, time.UTC), // Воскресенье
		},
		{
			name:          "WeekStep - Не нулевое время (Воскресенье)",
			inputTime:     time.Date(2023, 10, 29, 10, 30, 0, 0, time.UTC), // Воскресенье
			step:          WeekStep,
			expectedBegin: time.Date(2023, 10, 23, 0, 0, 0, 0, time.UTC),  // Понедельник
			expectedEnd:   time.Date(2023, 10, 30, 0, 0, 0, -1, time.UTC), // Воскресенье
		},
		{
			name:          "WeekStep - Нулевое время",
			inputTime:     time.Time{},
			step:          WeekStep,
			expectedBegin: time.Time{},
			expectedEnd:   time.Time{},
		},
		{
			name:          "MonthStep - Не нулевое время",
			inputTime:     time.Date(2023, 10, 27, 10, 30, 0, 0, time.UTC),
			step:          MonthStep,
			expectedBegin: time.Date(2023, 10, 1, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2023, 11, 1, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "MonthStep - Нулевое время",
			inputTime:     time.Time{},
			step:          MonthStep,
			expectedBegin: time.Time{},
			expectedEnd:   time.Time{},
		},
		{
			name:          "YearStep - Не нулевое время",
			inputTime:     time.Date(2023, 10, 27, 10, 30, 0, 0, time.UTC),
			step:          YearStep,
			expectedBegin: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2024, 1, 1, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "YearStep - Нулевое время",
			inputTime:     time.Time{},
			step:          YearStep,
			expectedBegin: time.Time{},
			expectedEnd:   time.Time{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			begin, end := GetIntervalByTime(tc.inputTime, tc.step)

			if !begin.Equal(tc.expectedBegin) {
				t.Errorf("Несоответствие времени начала: получено %v, ожидалось %v", begin, tc.expectedBegin)
			}
			if !end.Equal(tc.expectedEnd) {
				t.Errorf("Несоответствие времени конца: получено %v, ожидалось %v", end, tc.expectedEnd)
			}
		})
	}
}

// Дополнительные тесты для граничных случаев и более широкого охвата:

func TestGetIntervalByTime_EdgeCases(t *testing.T) {
	testCases := []struct {
		name          string
		inputTime     time.Time
		step          TimeInterval
		expectedBegin time.Time
		expectedEnd   time.Time
	}{
		{
			name:          "DayStep - Високосный год",
			inputTime:     time.Date(2024, 2, 29, 10, 30, 0, 0, time.UTC),
			step:          DayStep,
			expectedBegin: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2024, 3, 1, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "WeekStep - Первый день года",
			inputTime:     time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), // Воскресенье
			step:          WeekStep,
			expectedBegin: time.Date(2022, 12, 26, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2023, 1, 2, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "MonthStep - Последний день месяца",
			inputTime:     time.Date(2023, 12, 31, 10, 30, 0, 0, time.UTC),
			step:          MonthStep,
			expectedBegin: time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2024, 1, 1, 0, 0, 0, -1, time.UTC),
		},
		{
			name:          "YearStep - Первый день года",
			inputTime:     time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC),
			step:          YearStep,
			expectedBegin: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			expectedEnd:   time.Date(2024, 1, 1, 0, 0, 0, -1, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			begin, end := GetIntervalByTime(tc.inputTime, tc.step)

			if !begin.Equal(tc.expectedBegin) {
				t.Errorf("Несоответствие времени начала: получено %v, ожидалось %v", begin, tc.expectedBegin)
			}
			if !end.Equal(tc.expectedEnd) {
				t.Errorf("Несоответствие времени конца: получено %v, ожидалось %v", end, tc.expectedEnd)
			}
		})
	}
}

func TestGetIntervalByTime_NilTime(t *testing.T) {
	//  Демонстрирует, что nil время корректно обрабатывается (возвращает нулевые значения)
	var nilTime time.Time
	begin, end := GetIntervalByTime(nilTime, DayStep) // Используем DayStep как произвольный шаг

	if !begin.IsZero() || !end.IsZero() {
		t.Errorf("Тест с nil временем провален: ожидались нулевые значения, получено begin=%v, end=%v", begin, end)
	}
}

func TestIsIntersectPeriods(t *testing.T) {
	// Базовый период для тестов
	begin1 := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	end1 := time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		begin    time.Time
		end      time.Time
		expected bool
	}{
		{
			name:     "входящий интервал внутри интервала сущности",
			begin:    time.Date(2024, 1, 12, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "пересечение в начале",
			begin:    time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "пересечение в конце",
			begin:    time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "нет пересечения - до интервала",
			begin:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
		{
			name:     "нет пересечения - после интервала",
			begin:    time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 30, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
		{
			name:     "точное совпадение начала",
			begin:    time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "точное совпадение конца",
			begin:    time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "полное совпадение интервалов",
			begin:    time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
			end:      time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsIntersectPeriods(begin1, end1, tt.begin, tt.end)
			if result != tt.expected {
				t.Errorf("IsIntersectPeriods() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestFirstDayOfMonth(t *testing.T) {

	tests := []struct {
		name string
		date time.Time
		want time.Time
	}{
		{
			name: "#1",
			date: time.Date(2020, time.April, 10, 12, 45, 30, 10, time.UTC),
			want: time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "#2",
			date: time.Date(2020, time.March, 31, 10, 15, 45, 30, time.UTC),
			want: time.Date(2020, time.March, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, FirstDayOfMonth(tt.date))
	}
}

func TestLastDayOfMonth(t *testing.T) {

	loc := time.UTC

	tests := []struct {
		name     string
		input    time.Time
		expected time.Time
	}{
		{
			name:     "31 day month",
			input:    time.Date(2024, time.March, 10, 8, 0, 0, 0, loc),
			expected: time.Date(2024, time.March, 31, 0, 0, 0, 0, loc),
		},
		{
			name:     "30 day month",
			input:    time.Date(2024, time.April, 10, 8, 0, 0, 0, loc),
			expected: time.Date(2024, time.April, 30, 0, 0, 0, 0, loc),
		},
		{
			name:     "February leap year",
			input:    time.Date(2024, time.February, 10, 8, 0, 0, 0, loc),
			expected: time.Date(2024, time.February, 29, 0, 0, 0, 0, loc),
		},
		{
			name:     "February non leap year",
			input:    time.Date(2023, time.February, 10, 8, 0, 0, 0, loc),
			expected: time.Date(2023, time.February, 28, 0, 0, 0, 0, loc),
		},
		{
			name:     "December year rollover",
			input:    time.Date(2023, time.December, 15, 8, 0, 0, 0, loc),
			expected: time.Date(2023, time.December, 31, 0, 0, 0, 0, loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LastDayOfMonth(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStartOfWeek(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "Friday",
			in:   time.Date(2024, time.January, 5, 15, 20, 10, 1, loc),
			want: time.Date(2024, time.January, 1, 0, 0, 0, 0, loc),
		},
		{
			name: "Sunday",
			in:   time.Date(2024, time.January, 7, 23, 59, 59, 123, loc),
			want: time.Date(2024, time.January, 1, 0, 0, 0, 0, loc),
		},
		{
			name: "Monday",
			in:   time.Date(2024, time.January, 8, 7, 30, 0, 0, loc),
			want: time.Date(2024, time.January, 8, 0, 0, 0, 0, loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, StartOfWeek(tt.in))
		})
	}
}

func TestEndOfWeek(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "Friday",
			in:   time.Date(2024, time.January, 5, 15, 20, 10, 1, loc),
			want: time.Date(2024, time.January, 7, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
		{
			name: "Sunday",
			in:   time.Date(2024, time.January, 7, 23, 59, 59, 123, loc),
			want: time.Date(2024, time.January, 7, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
		{
			name: "Cross_month",
			in:   time.Date(2024, time.March, 1, 12, 0, 0, 0, loc),
			want: time.Date(2024, time.March, 3, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, EndOfWeek(tt.in))
		})
	}
}

func TestStartOfMonth(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "middle_of_month",
			in:   time.Date(2024, time.March, 15, 11, 45, 30, 100, loc),
			want: time.Date(2024, time.March, 1, 0, 0, 0, 0, loc),
		},
		{
			name: "already_first_day",
			in:   time.Date(2024, time.March, 1, 18, 0, 0, 0, loc),
			want: time.Date(2024, time.March, 1, 0, 0, 0, 0, loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FirstDayOfMonth(tt.in))
		})
	}
}

func TestEndOfMonth(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "31_days_month",
			in:   time.Date(2024, time.January, 10, 15, 20, 10, 1, loc),
			want: time.Date(2024, time.January, 31, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
		{
			name: "leap_year_february",
			in:   time.Date(2024, time.February, 10, 15, 20, 10, 1, loc),
			want: time.Date(2024, time.February, 29, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
		{
			name: "december_rollover",
			in:   time.Date(2023, time.December, 10, 15, 20, 10, 1, loc),
			want: time.Date(2023, time.December, 31, 23, 59, 59, int(time.Second-time.Nanosecond), loc),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, DayEnd(LastDayOfMonth(tt.in)))
		})
	}
}

func TestToHourDuration(t *testing.T) {
	assert.Equal(t, 15*time.Hour, ToHourDuration(15))
	assert.Equal(t, 15*time.Hour, ToHourDuration(15.0))
	assert.Equal(t, time.Duration(0), ToHourDuration(0))
	assert.Equal(t, time.Duration(0), ToHourDuration(-5))
}

func TestGetMonthTitleByDate(t *testing.T) {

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

			date := time.Date(2024, tt.month, 1, 0, 0, 0, 0, time.UTC)
			got := GetMonthTitleByDate(date)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsBeginningOfDay(t *testing.T) {

	tests := []struct {
		name string
		t    time.Time
		want bool
	}{
		{
			name: "Exactly midnight",
			t:    time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			want: true,
		},
		{
			name: "One nanosecond past midnight",
			t:    time.Date(2024, 1, 15, 0, 0, 0, 1, time.UTC),
			want: false,
		},
		{
			name: "One second past midnight",
			t:    time.Date(2024, 1, 15, 0, 0, 1, 0, time.UTC),
			want: false,
		},
		{
			name: "12 hours past midnight",
			t:    time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
			want: false,
		},
		{
			name: "End of Day",
			t:    time.Date(2024, 1, 15, 23, 59, 59, 0, time.UTC),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsBeginningOfDay(tt.t)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPeriodToSlice(t *testing.T) {

	t.Run("Three-day period", func(t *testing.T) {

		begin := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC)

		got := PeriodToSlice(begin, end)

		want := []time.Time{
			begin,
			time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC),
			end,
		}

		assert.Equal(t, want, got)
	})

	t.Run("Single day (begin == end)", func(t *testing.T) {

		day := time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC)

		got := PeriodToSlice(day, day)

		want := []time.Time{day}

		assert.Equal(t, want, got)
	})

	t.Run("Begin after end returns empty", func(t *testing.T) {

		begin := time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC)
		end := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

		got := PeriodToSlice(begin, end)

		assert.Nil(t, got)
	})
}

func TestPeriodToMap(t *testing.T) {

	t.Run("Three-day period", func(t *testing.T) {

		begin := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC)

		got := PeriodToMap(begin, end)

		assert.Len(t, got, 3)

		assert.Contains(t, got, begin)
		assert.Contains(t, got, time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC))
		assert.Contains(t, got, end)
	})

	t.Run("Single day", func(t *testing.T) {

		day := time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC)

		got := PeriodToMap(day, day)

		assert.Len(t, got, 1)

		assert.Contains(t, got, day)
	})

	t.Run("begin after end returns empty map", func(t *testing.T) {

		begin := time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC)
		end := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

		got := PeriodToMap(begin, end)

		assert.Empty(t, got)
	})
}

func TestAfterOrEqual(t *testing.T) {

	t1 := time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC)

	assert.True(t, AfterOrEqual(t1, t2), "t1 is after t2")
	assert.False(t, AfterOrEqual(t2, t1), "t2 is before t1")
	assert.True(t, AfterOrEqual(t1, t1), "equal times")
}

func TestBeforeOrEqual(t *testing.T) {

	t1 := time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC)

	assert.True(t, BeforeOrEqual(t1, t2), "t1 is before t2")
	assert.False(t, BeforeOrEqual(t2, t1), "t2 is after t1")
	assert.True(t, BeforeOrEqual(t1, t1), "equal times")

}

func TestParseTime(t *testing.T) {

	tests := []struct {
		name    string
		value   string
		want    time.Time
		wantErr bool
	}{
		{
			name:  "Short format 15:04",
			value: "14:30",
			want:  time.Date(0, 1, 1, 14, 30, 0, 0, time.UTC),
		},
		{
			name:  "Long format 15:04:05",
			value: "09:15:45",
			want:  time.Date(0, 1, 1, 9, 15, 45, 0, time.UTC),
		},
		{
			name:    "Invalid format",
			value:   "not-a-time",
			wantErr: true,
		},
		{
			name:  "Midnight",
			value: "00:00",
			want:  time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := ParseTime(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseDateInLocation(t *testing.T) {

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	tests := []struct {
		name    string
		value   string
		wantErr bool
		want    time.Time
	}{
		{
			name:  "ISO format YYYY-MM-DD",
			value: "2024-01-15",
			want:  time.Date(2024, time.January, 15, 0, 0, 0, 0, loc),
		},
		{
			name:  "DD.MM.YYYY",
			value: "15.01.2024",
			want:  time.Date(2024, time.January, 15, 0, 0, 0, 0, loc),
		},
		{
			name:  "DD-MM-YYYY",
			value: "15-01-2024",
			want:  time.Date(2024, time.January, 15, 0, 0, 0, 0, loc),
		},
		{
			name:  "DD/MM/YYYY",
			value: "15/01/2024",
			want:  time.Date(2024, time.January, 15, 0, 0, 0, 0, loc),
		},
		{
			name:    "invalid format",
			value:   "not-a-date",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := ParseDateInLocation(tt.value, loc)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)

		})
	}
}

func TestDayStart(t *testing.T) {

	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "Truncates to midnight",
			in:   time.Date(2024, time.January, 15, 14, 30, 45, 100, time.UTC),
			want: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Already midnight unchanged",
			in:   time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
			want: time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DayStart(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBetween(t *testing.T) {

	left := time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC)
	right := time.Date(2024, time.January, 20, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		tm   time.Time
		want bool
	}{
		{
			name: "Exactly at left bound",
			tm:   left,
			want: true,
		},
		{
			name: "Exactly at right bound",
			tm:   right,
			want: true,
		},
		{
			name: "Inside",
			tm:   time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
			want: true,
		},
		{
			name: "Before left",
			tm:   time.Date(2024, time.January, 9, 23, 59, 59, 0, time.UTC),
			want: false,
		},
		{
			name: "After right",
			tm:   time.Date(2024, time.January, 20, 0, 0, 1, 0, time.UTC),
			want: false,
		},
		{
			name: "Zero time",
			tm:   time.Time{},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Between(left, right, tt.tm)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTimeToFloat(t *testing.T) {

	tests := []struct {
		name  string
		input string
		want  interface{}
	}{
		{
			name:  "Midnight 00:00",
			input: "00:00",
			want:  0.0,
		},
		{
			name:  "Noon 12:00",
			input: "12:00",
			want:  0.5,
		},
		{
			name:  "End of day 24:00",
			input: "24:00",
			want:  1.0,
		},
		{
			name:  "Invalid format returns original string",
			input: "24:30:20",
			want:  "24:30:20",
		},
		{
			name:  "06:00",
			input: "06:00",
			want:  0.25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TimeToFloat(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestToUTC(t *testing.T) {

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	t.Run("converts to UTC without changing clock values", func(t *testing.T) {

		original := time.Date(2024, time.January, 15, 10, 30, 45, 123456789, loc)

		got := ToUTC(original)

		want := time.Date(2024, time.January, 15, 10, 30, 45, 123456789, time.UTC)

		assert.Equal(t, want, got)
	})

	t.Run("already UTC unchanged", func(t *testing.T) {

		original := time.Date(2024, time.January, 15, 10, 30, 45, 0, time.UTC)

		got := ToUTC(original)

		assert.Equal(t, original, got)
	})
}

func TestSplitIntervalByStep(t *testing.T) {
	tests := []struct {
		name  string
		start time.Time
		end   time.Time
		step  int
		want  []time.Time
	}{
		{
			name:  "60-minute step, 1 hour interval",
			start: time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
			end:   time.Date(2024, time.January, 1, 9, 0, 0, 0, time.UTC),
			step:  60,
			want: []time.Time{
				time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
			},
		},
		{
			name:  "30-minute step, 1 hour interval",
			start: time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
			end:   time.Date(2024, time.January, 1, 9, 0, 0, 0, time.UTC),
			step:  30,
			want: []time.Time{
				time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
				time.Date(2024, time.January, 1, 8, 30, 0, 0, time.UTC),
			},
		},
		{
			name:  "15-minute step, 1 hour interval",
			start: time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
			end:   time.Date(2024, time.January, 1, 9, 0, 0, 0, time.UTC),
			step:  15,
			want: []time.Time{
				time.Date(2024, time.January, 1, 8, 0, 0, 0, time.UTC),
				time.Date(2024, time.January, 1, 8, 15, 0, 0, time.UTC),
				time.Date(2024, time.January, 1, 8, 30, 0, 0, time.UTC),
				time.Date(2024, time.January, 1, 8, 45, 0, 0, time.UTC),
			},
		},
		{
			name:  "Start equals end - empty result",
			start: time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
			want:  nil,
		},
		{
			name:  "Start after end - empty result",
			start: time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC),
			end:   time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitIntervalByStep(tt.start, tt.end, tt.step)
			assert.Equal(t, tt.want, got)
		})
	}
}
