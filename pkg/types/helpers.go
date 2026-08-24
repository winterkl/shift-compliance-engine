package types

import (
	"regexp"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

const dateTimeRegex = `^\d{2}.\d{2}.\d{4} \d{2}:\d{2}:\d{2}$`

func stringToTime(strTime, format string) time.Time {
	if strTime == "" || format == "" {
		return time.Time{}
	}

	t, _ := time.Parse(format, strTime)

	return t
}

func stringToDefaultTime(strTime string) time.Time {

	format := time_utils.DateTimeLayout
	if matched, _ := regexp.MatchString(dateTimeRegex, strTime); !matched {
		format = time_utils.ShortDateTimeLayout
	}
	return stringToTime(strTime, format)
}

func timeToString(t time.Time, format string) string {
	return t.Format(format)
}

func timeToDefaultString(t time.Time) string {
	return timeToString(t, time_utils.DateTimeLayout)
}
