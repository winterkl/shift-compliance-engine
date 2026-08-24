package types

import (
	"encoding/json"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── DateTime ────────────────────────────────────────────────────────────────

func TestDateTime_MarshalJSON(t *testing.T) {

	tests := []struct {
		name string
		dt   DateTime
		want string
	}{
		{
			name: "Date with time",
			dt:   DateTime(time.Date(2025, 3, 15, 10, 30, 45, 0, time.UTC)),
			want: `"15.03.2025 10:30:45"`,
		},
		{
			name: "Zero datetime",
			dt:   DateTime(time.Time{}),
			want: `"01.01.0001 00:00:00"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			data, err := json.Marshal(tt.dt)
			require.NoError(t, err)

			assert.Equal(t, tt.want, string(data))
		})
	}
}

func TestDateTime_UnmarshalJSON(t *testing.T) {

	tests := []struct {
		name string
		str  string
		want DateTime
	}{
		{
			name: "Full format with seconds",
			str:  `"15.03.2025 10:30:45"`,
			want: DateTime(time.Date(2025, 3, 15, 10, 30, 45, 0, time.UTC)),
		},
		{
			name: "Short format without seconds",
			str:  `"15.03.2025 10:30"`,
			want: DateTime(time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			var dateTime DateTime

			err := json.Unmarshal([]byte(tt.str), &dateTime)
			require.NoError(t, err)

			assert.Equal(t, tt.want, dateTime)
		})
	}

}

func TestDateTime_ToString(t *testing.T) {

	dt := DateTime(time.Date(2025, 1, 20, 9, 5, 3, 0, time.UTC))

	want := "20.01.2025 09:05:03"
	got := dt.ToString()

	assert.Equal(t, want, got)
}

func TestDateTime_SetStartDateToStartDay(t *testing.T) {

	dt := DateTime(time.Date(2025, 6, 10, 14, 30, 45, 0, time.UTC))

	want := time.Date(2025, 6, 10, 0, 0, 0, 0, time.UTC)
	got := dt.SetStartDateToStartDay()

	assert.Equal(t, want, got)
}

func TestDateTime_SetEndDateToEndDay(t *testing.T) {
	dt := DateTime(time.Date(2025, 6, 10, 14, 30, 45, 0, time.UTC))

	want := time.Date(2025, 6, 10, 23, 59, 59, 0, time.UTC)
	got := dt.SetEndDateToEndDay()

	assert.Equal(t, want, got)
}

// ─── DateTimeWithoutSecond ────────────────────────────────────────────────────

func TestDateTimeWithoutSecond_MarshalJSON(t *testing.T) {

	dt := DateTimeWithoutSecond(time.Date(2025, 7, 4, 11, 25, 0, 0, time.UTC))

	want := `"04.07.2025 11:25"`
	data, err := json.Marshal(dt)
	require.NoError(t, err)

	assert.Equal(t, want, string(data))
}

func TestDateTimeWithoutSecond_ToString(t *testing.T) {

	dt := DateTimeWithoutSecond(time.Date(2025, 7, 4, 11, 25, 0, 0, time.UTC))

	want := "04.07.2025 11:25:00"
	// ToString uses DateTimeLayout (with seconds)
	got := dt.ToString()

	assert.Equal(t, want, got)
}

// ─── ShortTime ────────────────────────────────────────────────────────────────

func TestShortTime_MarshalJSON(t *testing.T) {

	st := ShortTime(time.Date(1, 1, 1, 14, 30, 0, 0, time.UTC))

	want := `"14:30"`
	data, err := json.Marshal(st)
	require.NoError(t, err)

	assert.Equal(t, want, string(data))
}

func TestShortTime_UnmarshalJSON(t *testing.T) {

	tests := []struct {
		name  string
		input string
		want  ShortTime
	}{
		{
			name:  "Normal time",
			input: `"09:45"`,
			want:  ShortTime(time.Date(1, 1, 1, 9, 45, 0, 0, time.UTC)),
		},
		{
			name:  "Midnight",
			input: `"00:00"`,
			want:  ShortTime(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
		},
		{
			name:  "End of day",
			input: `"23:59"`,
			want:  ShortTime(time.Date(1, 1, 1, 23, 59, 0, 0, time.UTC)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			var st ShortTime
			err := json.Unmarshal([]byte(tt.input), &st)
			require.NoError(t, err)

			assert.Equal(t, tt.want, st)
		})
	}
}

// ─── Time ─────────────────────────────────────────────────────────────────────

func TestTime_MarshalJSON(t *testing.T) {

	ti := Time(time.Date(1, 1, 1, 8, 15, 30, 0, time.UTC))

	want := `"08:15:30"`
	data, err := json.Marshal(ti)
	require.NoError(t, err)

	assert.Equal(t, want, string(data))
}

func TestTime_UnmarshalJSON(t *testing.T) {

	tests := []struct {
		name  string
		input string
		want  Time
	}{
		{
			name:  "normal time with seconds",
			input: `"14:30:45"`,
			want:  Time(time.Date(1, 1, 1, 14, 30, 45, 0, time.UTC)),
		},
		{
			name:  "midnight",
			input: `"00:00:00"`,
			want:  Time(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var ti Time

			err := json.Unmarshal([]byte(tt.input), &ti)
			require.NoError(t, err)

			assert.Equal(t, tt.want, ti)
		})
	}
}

// ─── Date.ToTime ─────────────────────────────────────────────────────────────

func TestDate_ToTime(t *testing.T) {

	original := time.Date(2025, 5, 20, 0, 0, 0, 0, time.UTC)

	d := Date(original)
	got := d.ToTime()

	assert.Equal(t, original, got)
}

// ─── SortedInt ────────────────────────────────────────────────────────────────

func TestSortedInt_Less(t *testing.T) {

	si := SortedInt{
		{Key: "a", Val: 3},
		{Key: "b", Val: 1},
	}

	assert.False(t, si.Less(0, 1), "index 0 (Val=3) is not < index 1 (Val=1)")
	assert.True(t, si.Less(1, 0), "index 1 (Val=1) < index 0 (Val=3)")
	assert.False(t, si.Less(0, 0), "equal values - not less")
}

func TestSortedInt_Swap(t *testing.T) {

	si := SortedInt{
		{Key: "a", Val: 3},
		{Key: "b", Val: 1},
	}

	si.Swap(0, 1)

	assert.Equal(t, KeyValInt{Key: "b", Val: 1}, si[0])
	assert.Equal(t, KeyValInt{Key: "a", Val: 3}, si[1])
}

func TestSortedInt_ToMap(t *testing.T) {

	si := SortedInt{
		{Key: "alpha", Val: 10},
		{Key: "beta", Val: 20},
		{Key: "gamma", Val: 30},
	}

	got := si.ToMap()

	assert.Equal(t, map[string]int{"alpha": 10, "beta": 20, "gamma": 30}, got)
}

func TestSortedInt_Sort(t *testing.T) {

	si := SortedInt{
		{Key: "c", Val: 3},
		{Key: "a", Val: 1},
		{Key: "b", Val: 2},
	}

	sort.Sort(si)

	assert.Equal(t, KeyValInt{Key: "a", Val: 1}, si[0])
	assert.Equal(t, KeyValInt{Key: "b", Val: 2}, si[1])
	assert.Equal(t, KeyValInt{Key: "c", Val: 3}, si[2])
}
