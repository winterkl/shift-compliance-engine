package types

import (
	"encoding/json"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type Time time.Time

func (t Time) MarshalJSON() ([]byte, error) {
	str := timeToString(time.Time(t), time_utils.LongTimeLayout)
	return json.Marshal(str)
}

func (t *Time) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	pt := stringToTime(s, time_utils.LongTimeLayout)
	pt = time.Date(1, 1, 1, pt.Hour(), pt.Minute(), pt.Second(), 0, time.UTC)

	*t = Time(pt)

	return nil
}
