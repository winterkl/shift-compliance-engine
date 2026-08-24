package date

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	app_errors "github.com/winterkl/shift-compliance-engine/internal/apperrors"
)

// Вспомогательная функция для создания даты (UTC)
func d(year int, month time.Month, day, hour, min int) time.Time {
	return time.Date(year, month, day, hour, min, 0, 0, time.UTC)
}

func TestPeriod_IsZero(t *testing.T) {
	t.Run("Nil pointer", func(t *testing.T) {
		var p *Period
		assert.True(t, p.IsZero())
	})

	t.Run("Zero value struct", func(t *testing.T) {
		p := &Period{}
		assert.True(t, p.IsZero())
	})

	t.Run("Non-zero struct", func(t *testing.T) {
		p := &Period{Begin: time.Now(), End: time.Now()}
		assert.False(t, p.IsZero())
	})
}

func TestPeriod_Contains(t *testing.T) {
	start := d(2023, 1, 10, 0, 0)
	end := d(2023, 1, 20, 0, 0)
	p := Period{Begin: start, End: end}

	tests := []struct {
		name string
		date time.Time
		want bool
	}{
		{"Before range", d(2023, 1, 9, 23, 59), false},
		{"Exact start", start, true},
		{"Inside range", d(2023, 1, 15, 12, 0), true},
		{"Exact end", end, true},
		{"After range", d(2023, 1, 20, 0, 1), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, p.Contains(tt.date))
		})
	}
}

func TestPeriod_Validate(t *testing.T) {
	t.Run("Valid period", func(t *testing.T) {
		p := Period{Begin: d(2023, 1, 1, 0, 0), End: d(2023, 1, 2, 0, 0)}
		assert.NoError(t, p.Validate())
	})

	t.Run("Invalid: Begin after End", func(t *testing.T) {
		p := Period{Begin: d(2023, 1, 5, 0, 0), End: d(2023, 1, 1, 0, 0)}
		err := p.Validate()
		var target *app_errors.InvalidValue
		assert.Error(t, err, &target)
	})

	t.Run("Invalid: Zero values", func(t *testing.T) {
		p := Period{}
		err := p.Validate()
		var target *PeriodIsEmpty
		assert.Error(t, err, &target)
	})
}

func TestPeriod_String(t *testing.T) {
	p := Period{
		Begin: d(2023, 5, 15, 0, 0),
		End:   d(2023, 6, 20, 0, 0),
	}
	assert.Equal(t, "15.05.2023 - 20.06.2023", p.String())
}

func TestPeriod_UnmarshalJSON(t *testing.T) {
	t.Run("Valid JSON", func(t *testing.T) {
		jsonStr := []byte(`{"begin": "01.01.2023", "end": "31.01.2023"}`)
		var p Period
		err := json.Unmarshal(jsonStr, &p)
		require.NoError(t, err)

		assert.Equal(t, d(2023, 1, 1, 0, 0), p.Begin)
		assert.Equal(t, d(2023, 1, 31, 0, 0), p.End)
	})

	t.Run("Invalid Date Format", func(t *testing.T) {
		jsonStr := []byte(`{"begin": "2023-01-01", "end": "2023-01-31"}`)
		var p Period
		err := json.Unmarshal(jsonStr, &p)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ошибка при размаршалировании")
	})

	t.Run("Invalid JSON structure", func(t *testing.T) {
		jsonStr := []byte(`Not a json`)
		var p Period
		err := json.Unmarshal(jsonStr, &p)
		assert.Error(t, err)
	})
}

func TestPeriod_SetStartEndDay(t *testing.T) {
	rawStart := d(2023, 1, 1, 15, 30)
	rawEnd := d(2023, 1, 5, 10, 45)

	p := Period{Begin: rawStart, End: rawEnd}

	t.Run("SetStartDateToStartDay", func(t *testing.T) {
		p.SetStartDateToStartDay()
		// Должно стать 00:00:00
		assert.Equal(t, d(2023, 1, 1, 0, 0), p.Begin)
	})

	t.Run("SetEndDateToEndDay", func(t *testing.T) {
		p.SetEndDateToEndDay()
		// Должно стать 23:59:59
		expected := time.Date(2023, 1, 5, 23, 59, 59, 0, time.UTC)
		assert.Equal(t, expected, p.End)
	})
}

func TestPeriod_GetStartEndDay(t *testing.T) {
	rawStart := d(2023, 1, 1, 15, 30)
	rawEnd := d(2023, 1, 5, 10, 45)
	p := Period{Begin: rawStart, End: rawEnd}

	t.Run("GetStartDateToStartDay", func(t *testing.T) {
		got := p.GetStartDateToStartDay()
		assert.Equal(t, d(2023, 1, 1, 0, 0), got)
		// Проверяем, что исходная структура НЕ изменилась
		assert.Equal(t, rawStart, p.Begin)
	})

	t.Run("GetEndDateToEndDay", func(t *testing.T) {
		got := p.GetEndDateToEndDay()
		expected := time.Date(2023, 1, 5, 23, 59, 59, 0, time.UTC)
		assert.Equal(t, expected, got)
		// Проверяем, что исходная структура НЕ изменилась
		assert.Equal(t, rawEnd, p.End)
	})
}

func TestPeriod_GetDurationDays(t *testing.T) {
	tests := []struct {
		name string
		p    Period
		want int
	}{
		{
			name: "Exactly 1 day (24 hours)",
			p:    Period{Begin: d(2023, 1, 1, 10, 0), End: d(2023, 1, 2, 10, 0)},
			want: 1,
		},
		{
			name: "Same day (5 hours)",
			p:    Period{Begin: d(2023, 1, 1, 10, 0), End: d(2023, 1, 1, 15, 0)},
			want: 0,
		},
		{
			name: "Almost 1 day (23 hours)",
			p:    Period{Begin: d(2023, 1, 1, 10, 0), End: d(2023, 1, 2, 9, 0)},
			want: 0, // Целочисленное деление
		},
		{
			name: "Multiple days",
			p:    Period{Begin: d(2023, 1, 1, 0, 0), End: d(2023, 1, 11, 0, 0)},
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.p.GetDurationDays())
		})
	}
}

func TestPeriod_GetErrIfNotEqualFourWeeks(t *testing.T) {
	// 4 недели = 28 дней. Но код проверяет diff = 27 (потому что 24 часа * 27).
	// Если период [01.01 00:00 ... 28.01 00:00], то diff = 27 дней.

	t.Run("Valid 4 weeks (27 days diff)", func(t *testing.T) {
		// С 1-го по 28-е число того же времени = 27 суток разницы
		p := Period{Begin: d(2023, 1, 1, 0, 0), End: d(2023, 1, 28, 0, 0)}
		assert.NoError(t, p.GetErrIfNotEqualFourWeeks())
	})

	t.Run("Invalid duration", func(t *testing.T) {
		p := Period{Begin: d(2023, 1, 1, 0, 0), End: d(2023, 1, 2, 0, 0)}
		assert.Error(t, p.GetErrIfNotEqualFourWeeks())
	})
}

func TestPeriod_GetErrIfNotStartOnMonday(t *testing.T) {
	t.Run("Starts on Monday", func(t *testing.T) {
		// 2 января 2023 - Понедельник
		p := Period{Begin: d(2023, 1, 2, 0, 0), End: d(2023, 1, 3, 0, 0)}
		assert.NoError(t, p.GetErrIfNotStartOnMonday())
	})

	t.Run("Starts on Sunday", func(t *testing.T) {
		// 1 января 2023 - Воскресенье
		p := Period{Begin: d(2023, 1, 1, 0, 0), End: d(2023, 1, 2, 0, 0)}
		assert.Error(t, p.GetErrIfNotStartOnMonday())
	})
}

func TestPeriod_IsTimesCorrect(t *testing.T) {
	// Проверка кратности минут
	p := Period{
		Begin: d(2023, 1, 1, 10, 15), // :15
		End:   d(2023, 1, 1, 12, 30), // :30
	}

	t.Run("Correct multiplicity 15", func(t *testing.T) {
		assert.NoError(t, p.IsTimesCorrect(15))
	})

	t.Run("Correct multiplicity 5", func(t *testing.T) {
		assert.NoError(t, p.IsTimesCorrect(5))
	})

	t.Run("Incorrect begin time for 10", func(t *testing.T) {
		// 15 не делится на 10
		assert.Error(t, p.IsTimesCorrect(10))
	})

	t.Run("Incorrect end time", func(t *testing.T) {
		pBad := Period{Begin: d(2023, 1, 1, 10, 0), End: d(2023, 1, 1, 10, 7)}
		assert.Error(t, pBad.IsTimesCorrect(5))
	})
}

func TestPeriod_IntervalPerYearMonth(t *testing.T) {
	p := Period{
		Begin: d(2023, 1, 31, 0, 0),
		End:   d(2023, 2, 2, 0, 0),
	}

	res := p.IntervalPerYearMonth()

	// Ожидаем 2023 год, месяцы Январь(1) и Февраль(2)
	require.Contains(t, res, 2023)
	assert.Equal(t, []Month{1, 2}, res[2023])
}
