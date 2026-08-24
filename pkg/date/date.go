package date

import (
	"fmt"
	"math"
	"time"
)

type Weekday = int

const (
	Monday Weekday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

var Weekdays = []Weekday{
	Monday,
	Tuesday,
	Wednesday,
	Thursday,
	Friday,
	Saturday,
	Sunday,
}

func GetWeekDay(date time.Time) Weekday {
	return (Weekday(date.Weekday()) + 6) % 7
}

type Month = int

const (
	January Month = 1 + iota
	February
	March
	April
	May
	June
	July
	August
	September
	October
	November
	December
)

var Months = []Month{
	January,
	February,
	March,
	April,
	May,
	June,
	July,
	August,
	September,
	October,
	November,
	December,
}

var MapAliasMonth = map[Month]string{
	January:   "Январь",
	February:  "Февраль",
	March:     "Март",
	April:     "Апрель",
	May:       "Май",
	June:      "Июнь",
	July:      "Июль",
	August:    "Август",
	September: "Сентябрь",
	October:   "Октябрь",
	November:  "Ноябрь",
	December:  "Декабрь",
}

func GetMonth(date time.Time) Month {
	return Month(date.Month())
}

func SecondTo1504Format(seconds int) string {

	var isInvert bool
	if seconds < 0 {
		seconds = int(math.Abs(float64(seconds)))
		isInvert = true
	}

	hours := seconds / 3600
	minutes := math.Round(float64(seconds%3600) / 60.0)

	// Если при округлении получилось 60 минут
	if minutes == 60 {
		hours++
		minutes -= 60
	}

	if isInvert {
		return fmt.Sprintf("-%02d:%02d", hours, int(minutes))
	}
	return fmt.Sprintf("%02d:%02d", hours, int(minutes))
}

func SecondTo150405Format(seconds int) string {

	var isInvert bool
	if seconds < 0 {
		seconds = int(math.Abs(float64(seconds)))
		isInvert = true
	}

	hours := seconds / 3600
	minutes := seconds % 3600 / 60
	mathSeconds := math.Round(float64(seconds % 3600 % 60))

	if isInvert {
		return fmt.Sprintf("-%02d:%02d:%02d", hours, minutes, int(mathSeconds))
	}
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, int(mathSeconds))
}
