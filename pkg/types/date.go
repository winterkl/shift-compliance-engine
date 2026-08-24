package types

import (
	"encoding/json"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type Date time.Time

func (t Date) MarshalJSON() ([]byte, error) {

	date := time.Time(t)
	if date.IsZero() {
		return []byte("null"), nil
	}

	str := timeToString(date, time_utils.DateLayout)
	return json.Marshal(str)
}

func (t *Date) UnmarshalJSON(b []byte) error {

	var strDate string
	if err := json.Unmarshal(b, &strDate); err != nil {
		return err
	}

	if strDate == "" {
		return nil
	}

	// Фиксируем время в UTC
	pt, err := time.ParseInLocation(time_utils.DateLayout, strDate, time.UTC)
	if err != nil {
		return err
	}

	*t = Date(pt)

	return nil
}

func (t *Date) ToTime() time.Time {
	return time.Time(*t)
}

func ToTimeTime(dates []Date) []time.Time {

	if len(dates) == 0 {
		return nil
	}

	timeDates := make([]time.Time, len(dates))
	for ix := range dates {
		timeDates[ix] = dates[ix].ToTime()
	}
	return timeDates
}
