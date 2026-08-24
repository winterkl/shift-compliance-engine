package types

import (
	"encoding/json"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type DateTimeWithoutSecond time.Time

func (t DateTimeWithoutSecond) MarshalJSON() ([]byte, error) {
	str := timeToString(time.Time(t), time_utils.ShortDateTimeLayout)
	return json.Marshal(str)
}

func (t DateTimeWithoutSecond) ToString() string {
	return timeToDefaultString(time.Time(t))
}
