package time_utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	DateLayout          = "02.01.2006"
	DateTimeLayout      = "02.01.2006 15:04:05"
	ShortDateTimeLayout = "02.01.2006 15:04"
	ShortTimeLayout     = "15:04"
	LongTimeLayout      = "15:04:05"
	YearLayout          = "2006"
	FileDateLayout      = "2006-01-02"
)

const MonthInYear = 12

const DaysInYear = 365
const MinUnixYear = 1970

const OneMinuteToSeconds = 60
const OneHourToMinutes = 60

const SecondsInHalfMinute = 30
const OneHourToSeconds = 3600
const MinutesInDay = 1440

type TimeInterval string

type monthCyrillicTitle = string

const (
	January   monthCyrillicTitle = "Январь"
	February  monthCyrillicTitle = "Февраль"
	March     monthCyrillicTitle = "Март"
	April     monthCyrillicTitle = "Апрель"
	May       monthCyrillicTitle = "Май"
	June      monthCyrillicTitle = "Июнь"
	July      monthCyrillicTitle = "Июль"
	August    monthCyrillicTitle = "Август"
	September monthCyrillicTitle = "Сентябрь"
	October   monthCyrillicTitle = "Октябрь"
	November  monthCyrillicTitle = "Ноябрь"
	December  monthCyrillicTitle = "Декабрь"
)

func GetMonthTitleByDate(date time.Time) string {
	switch date.Month() {
	case time.January:
		return January
	case time.February:
		return February
	case time.March:
		return March
	case time.April:
		return April
	case time.May:
		return May
	case time.June:
		return June
	case time.July:
		return July
	case time.August:
		return August
	case time.September:
		return September
	case time.October:
		return October
	case time.November:
		return November
	case time.December:
		return December
	default:
		return ""
	}
}

const (
	DayStep   TimeInterval = "day"
	WeekStep  TimeInterval = "week"
	MonthStep TimeInterval = "month"
	YearStep  TimeInterval = "year"
)

func GetIntervalByTime(t time.Time, step TimeInterval) (begin time.Time, end time.Time) {
	if t.IsZero() {
		return begin, end
	}

	switch step {
	case DayStep:
		// Начало и конец дня
		begin = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		end = begin.AddDate(0, 0, 1).Add(-time.Nanosecond)
	case WeekStep:
		// Начало недели (понедельник)
		weekday := int(t.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		begin = time.Date(t.Year(), t.Month(), t.Day()-weekday+1, 0, 0, 0, 0, time.UTC)
		end = begin.AddDate(0, 0, 7).Add(-time.Nanosecond)
	case MonthStep:
		// Начало и конец месяца
		begin = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		end = begin.AddDate(0, 1, 0).Add(-time.Nanosecond)
	case YearStep:
		// Начало и конец года
		begin = time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		end = begin.AddDate(1, 0, 0).Add(-time.Nanosecond)
	}

	return begin, end
}

func IsBeginningOfDay(t time.Time) bool {
	startOfDay := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return t.Equal(startOfDay)
}

func RoundSecondToNearestMinute(seconds int) int {

	const borderSecondValueToRound = 30

	if partSeconds := seconds % OneMinuteToSeconds; partSeconds >= borderSecondValueToRound {
		seconds += OneMinuteToSeconds - partSeconds
	} else {
		seconds -= partSeconds
	}

	return seconds
}

func SplitToIntervals(sourceDates [2]time.Time, splitDates [2]time.Time) [][]time.Time {

	sourceBegin := sourceDates[0]
	sourceEnd := sourceDates[1]

	splitBegin := splitDates[0]
	splitEnd := splitDates[1]

	if splitBegin.Before(sourceBegin) {
		splitBegin = sourceBegin
	}
	if splitEnd.After(sourceEnd) {
		splitEnd = sourceEnd
	}

	var intervals [][]time.Time

	current := sourceBegin

	// Даты до левой границы
	var leftDates []time.Time
	for current.Before(splitBegin) {
		leftDates = append(leftDates, current)
		current = current.AddDate(0, 0, 1)
	}
	if len(leftDates) > 0 {
		intervals = append(intervals, leftDates)
	}

	// Даты середина
	var centerDates []time.Time
	for current.Before(splitEnd) || current.Equal(splitEnd) {
		centerDates = append(centerDates, current)
		current = current.AddDate(0, 0, 1)
	}
	if len(centerDates) > 0 {
		intervals = append(intervals, centerDates)
	}

	// Даты после правой границы
	var rightDates []time.Time
	for current.Before(sourceEnd) || current.Equal(sourceEnd) {
		rightDates = append(rightDates, current)
		current = current.AddDate(0, 0, 1)
	}
	if len(rightDates) > 0 {
		intervals = append(intervals, rightDates)
	}

	return intervals
}

func PeriodToSlice(begin, end time.Time) []time.Time {
	var dates []time.Time

	for ix := begin; ix.Before(end) || ix.Equal(end); ix = ix.AddDate(0, 0, 1) {
		dates = append(dates, ix)
	}

	return dates
}

func PeriodToMap(begin, end time.Time) map[time.Time]struct{} {
	days := int(end.Sub(begin).Hours()/24) + 1
	if days < 0 {
		days = 0 // Защита от перепутанных дат
	}

	dates := make(map[time.Time]struct{}, days)

	for ix := begin; ix.Before(end) || ix.Equal(end); ix = ix.AddDate(0, 0, 1) {
		dates[ix] = struct{}{}
	}

	return dates
}

func AfterOrEqual(t1, t2 time.Time) bool {
	return t1.After(t2) || t1.Equal(t2)
}

func BeforeOrEqual(t1, t2 time.Time) bool {
	return t1.Before(t2) || t1.Equal(t2)
}

func LastDayOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location())
}

func FirstDayOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func IsIntersectPeriods(begin1, end1, begin2, end2 time.Time) bool {
	return !(end2.Before(begin1) || end1.Before(begin2))
}

func ParseTime(value string) (time.Time, error) {
	layouts := []string{
		LongTimeLayout,
		ShortTimeLayout,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unknown time format: %s", value)
}

func ParseDateInLocation(value string, loc *time.Location) (time.Time, error) {
	layouts := []string{
		"2006-01-02",
		DateLayout,
		"02-01-2006",
		"02/01/2006",
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, loc); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unknown date format: %s", value)
}

// ToHourDuration конвертирует часы в time.Duration
func ToHourDuration[T int | float64](hours T) time.Duration {
	if hours <= 0 {
		return 0
	}

	return time.Duration(hours) * time.Hour
}

// StartOfWeek начало календарной недели (понедельник, 00:00)
func StartOfWeek(t time.Time) time.Time {
	day := int(t.Weekday())
	if day == 0 {
		day = 7
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, -(day - 1))
}

// EndOfWeek конец календарной недели
func EndOfWeek(t time.Time) time.Time {
	return StartOfWeek(t).AddDate(0, 0, 7).Add(-time.Nanosecond)
}

// DayStart начало дня
func DayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// DayEnd конец дня
func DayEnd(t time.Time) time.Time {
	return DayStart(t).AddDate(0, 0, 1).Add(-time.Nanosecond)
}

func Between(left, right, tm time.Time) bool {
	if tm.IsZero() {
		return false
	}
	return AfterOrEqual(tm, left) && BeforeOrEqual(tm, right)
}

func TimeToFloat(timeStr string) interface{} {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		return timeStr
	}
	h, _ := strconv.ParseFloat(parts[0], 64)
	m, _ := strconv.ParseFloat(parts[1], 64)

	return (h + m/60.0) / 24.0
}

func ToUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

func NowTimeUTC() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)
}

func NowDateUTC() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func SplitIntervalByStep(start time.Time, end time.Time, step int) []time.Time {

	intervalSize := time.Minute * time.Duration(step)
	var result []time.Time

	current := start.Truncate(intervalSize)
	for current.Before(end) {
		result = append(result, current)
		current = current.Add(intervalSize)
	}

	return result
}
