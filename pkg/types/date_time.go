package types

import (
	"encoding/json"
	"time"
)

type DateTime time.Time

func (t DateTime) MarshalJSON() ([]byte, error) {
	str := timeToDefaultString(time.Time(t))
	return json.Marshal(str)
}

func (t *DateTime) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	pt := stringToDefaultTime(s)

	*t = DateTime(pt)

	return nil
}

func (t DateTime) ToString() string {
	return timeToDefaultString(time.Time(t))
}

// SetStartDateToStartDay - Установить начало дня
func (t DateTime) SetStartDateToStartDay() time.Time {
	return time.Time(t).Truncate(time.Hour * 24)
}

// SetEndDateToEndDay - Установить конец дня
func (t DateTime) SetEndDateToEndDay() time.Time {
	return time.Date(time.Time(t).Year(), time.Time(t).Month(),
		time.Time(t).Day(), 23, 59, 59, 0, time.UTC)
}
