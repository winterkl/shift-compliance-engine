package period

import (
	"math"
	"slices"
	"sort"
	"time"
)

const (
	january = 1 + iota
	february
	march
	april
	may
	june
	july
	august
	september
	october
	november
	december
)

const (
	sunday = iota
	monday
	tuesday
	wednesday
	thursday
	friday
	saturday
)

var cyrillicMonth = map[time.Month]string{
	january:   "Январь",
	february:  "Февраль",
	march:     "Март",
	april:     "Апрель",
	may:       "Май",
	june:      "Июнь",
	july:      "Июль",
	august:    "Август",
	september: "Сентябрь",
	october:   "Октябрь",
	november:  "Ноябрь",
	december:  "Декабрь",
}

var cyrillicDaysOfWeek = map[time.Weekday]string{
	sunday:    "Воскресенье",
	monday:    "Понедельник",
	tuesday:   "Вторник",
	wednesday: "Среда",
	thursday:  "Четверг",
	friday:    "Пятница",
	saturday:  "Суббота",
}

var shortCyrillicDaysOfWeek = map[time.Weekday]string{
	sunday:    "Вс",
	monday:    "Пн",
	tuesday:   "Вт",
	wednesday: "Ср",
	thursday:  "Чт",
	friday:    "Пт",
	saturday:  "Сб",
}

func ValidateMonthNumber(month int) bool {
	_, ok := cyrillicMonth[time.Month(month)]
	return ok
}

func GetDaysMonthsFromPeriod(beginAt, endAt time.Time) map[int]map[int]int {
	results := make(map[int]map[int]int)

	if beginAt.After(endAt) {
		return results
	}

	beginYear, beginMonth := beginAt.Year(), beginAt.Month()
	endYear, endMonth := endAt.Year(), endAt.Month()

	begin := 12*beginYear + int(beginMonth) - 1
	end := 12*endYear + int(endMonth) - 1

	for d := begin; d <= end; d++ {
		m := d%12 + 1
		y := d / 12

		// 0-й день следующего месяца равен последнему дню текущего месяца
		daysInMonth := time.Date(y, time.Month(m+1), 0, 0, 0, 0, 0, beginAt.Location()).Day()

		daysCount := daysInMonth

		if d == begin && d == end {
			// Период внутри одного месяца
			daysCount = endAt.Day() - beginAt.Day() + 1
		} else if d == begin {
			// Первый месяц периода
			daysCount = daysInMonth - beginAt.Day() + 1
		} else if d == end {
			// Последний месяц периода
			daysCount = endAt.Day()
		}

		if _, exists := results[y]; !exists {
			results[y] = make(map[int]int)
		}
		results[y][m] = daysCount
	}

	return results
}

func GetMinMaxDate(dates []time.Time) (minx, max time.Time) {
	minDate := dates[0]
	maxDate := dates[0]

	for _, date := range dates {
		if date.Before(minDate) {
			minDate = date
		}

		if date.After(maxDate) {
			maxDate = date
		}
	}

	return minDate, maxDate
}

func GetMonthCyrillicTitle(month time.Month) string {
	return cyrillicMonth[month]
}

func GetDayOfWeekCyrillicTitle(day time.Weekday) string {
	return cyrillicDaysOfWeek[day]
}

func GetDayOfWeeksShortTitle() map[time.Weekday]string {
	return shortCyrillicDaysOfWeek
}

func GetDayOfWeekShortCyrillicTitle(day time.Weekday) string {
	return shortCyrillicDaysOfWeek[day]
}

func To5(time time.Time) int {
	hours := time.Hour()
	minutes := time.Minute()
	return int(math.Floor(float64(hours)*12 + math.Ceil(float64(minutes)/5)))
}

func ToTime(five int) time.Time {
	return time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(five*5) * time.Minute)
}

func CreatePeriod(beginAt, endAt time.Time) []time.Time {
	var dates []time.Time

	current := beginAt
	for current.Before(endAt) || current.Equal(endAt) {
		dates = append(dates, current)
		current = current.AddDate(0, 0, 1)
	}

	return dates
}

func CreateMapPeriod(beginAt, endAt time.Time) map[int64]time.Time {
	dates := make(map[int64]time.Time)

	current := beginAt
	for current.Before(endAt) || current.Equal(endAt) {
		dates[current.Unix()] = current
		current = current.AddDate(0, 0, 1)
	}

	return dates
}

func SplitPeriodsIntersect(shiftPeriods [][]time.Time, dates []time.Time) [][]time.Time {
	// Даты, которые входят в периоды смен
	var issetDates []time.Time

	for _, date := range dates {
		for _, shiftPeriod := range shiftPeriods {
			if slices.Contains(shiftPeriod, date) {
				issetDates = append(issetDates, date)
				break
			}
		}
	}
	// Разбивка дней на периоды
	datesPeriods := SplitPeriod(issetDates)

	var newPeriods [][]time.Time
	// Проходим по всем периодам смен
	for _, shiftPeriod := range shiftPeriods {
		// Новые периоды
		var news [][]time.Time
		// Проходим по всем периодам дней
		for _, period := range datesPeriods {
			// Пересекающиеся с периодом смены дни образуют новые смены
			intersect := intersectPeriods(shiftPeriod, period)
			if len(intersect) > 0 {
				news = append(news, intersect)
			}
		}

		// Если не было пересечений, значит дни не затрагивают текущую смену и добавляем ее целиком
		if len(news) == 0 {
			newPeriods = append(newPeriods, shiftPeriod)
		} else {
			// Если пересечения были, значит нам нужно разбить смену на периоды
			// Определяем дни смены, которые не пересекаются с днями для изменения и преобразуем эти дни в периоды
			shiftDiffDates := diffPeriods(shiftPeriod, news...)

			if len(shiftDiffDates) > 0 {
				shiftDiffPeriods := SplitPeriod(shiftDiffDates)
				newPeriods = append(newPeriods, shiftDiffPeriods...)
			}

			newPeriods = append(newPeriods, news...)
		}
	}

	sort.Slice(newPeriods, func(i, j int) bool {
		for key := range newPeriods[i] {
			return newPeriods[i][key].Before(newPeriods[j][key])
		}
		return false
	})

	return newPeriods
}

func SplitPeriod(dates []time.Time) [][]time.Time {

	if len(dates) == 0 {
		return nil
	}

	dayDates := make(map[int64]time.Time)

	for _, dayDate := range dates {
		// Убираем дубли
		dayDates[dayDate.Unix()] = dayDate.UTC().Truncate(24 * time.Hour)
	}

	// Сортируем
	var sortedDays []int64
	for day := range dayDates {
		sortedDays = append(sortedDays, day)
	}
	sort.Slice(sortedDays, func(i, j int) bool {
		return sortedDays[i] < sortedDays[j]
	})

	var periods [][]time.Time
	var period []time.Time

	var prev time.Time
	for _, day := range sortedDays {
		date := dayDates[day]
		if prev.IsZero() {
			prev = date
			period = append(period, date)
			continue
		}

		if date.Sub(prev).Hours() > 24 {
			periods = append(periods, period)
			period = []time.Time{}
		}
		period = append(period, date)
		prev = date
	}
	periods = append(periods, period)

	return periods
}

func IsMonthExtremes(begin, end time.Time) bool {
	if begin.Day() != 1 {
		return false
	}

	nextEndDay := end.AddDate(0, 0, 1)
	if nextEndDay.Day() != 1 {
		return false
	}

	return true
}

// Выбирает те элементы period, которых нет в periods
func diffPeriods(period []time.Time, periods ...[]time.Time) []time.Time {

	var result []time.Time
	for key, date := range period {
		var isIn bool
		for _, diffPeriod := range periods {
			isIn = slices.Contains(diffPeriod, date)
		}
		if !isIn {
			result = append(result, period[key])
		}
	}

	return result
}

// Пересечение period1 c period 2
func intersectPeriods(period1, period2 []time.Time) []time.Time {

	var result []time.Time
	for key, date := range period1 {
		if slices.Contains(period2, date) {
			result = append(result, period1[key])
		}
	}

	return result
}

type Interval struct {
	Start time.Time
	End   time.Time
}

func GetIntervalsByRange(startRange, endRange time.Time, step int) []Interval {
	var intervals []Interval
	for current := startRange; current.Before(endRange); {

		nextRange := current.Add(time.Minute * time.Duration(step))

		intervals = append(intervals, Interval{
			Start: current,
			End:   nextRange,
		})

		current = nextRange
	}
	return intervals
}

func SplitByMonth(begin, end time.Time) [][2]time.Time {

	var result [][2]time.Time
	var iBegin, iEnd time.Time

	current := begin
	for current.Before(end) || current.Equal(end) {

		iBegin = current

		nextMonth := time.Date(current.Year(), current.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		if nextMonth.After(end) {
			iEnd = end
		} else {
			iEnd = nextMonth.AddDate(0, 0, -1)
		}

		result = append(result, [2]time.Time{iBegin, iEnd})
		current = nextMonth
	}

	return result
}

func StartOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func GetFullMonths(start, end time.Time) []time.Time {
	var fullMonths []time.Time

	// Начинаем с первого дня текущего месяца, если start - это первое число
	current := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)

	// Если start не первое число, переходим к следующему месяцу
	if start.Day() > 1 {
		current = current.AddDate(0, 1, 0)
	}

	// Перебираем месяцы до конца периода
	for current.Before(end) {
		// Получаем последний день текущего месяца
		lastDayOfMonth := time.Date(current.Year(), current.Month()+1, 0, 0, 0, 0, 0, time.UTC)

		// Если последний день месяца <= конечной дате, то месяц полный
		if lastDayOfMonth.Before(end) || lastDayOfMonth.Equal(end) {
			fullMonths = append(fullMonths, current)
		}
		current = current.AddDate(0, 1, 0)
	}

	return fullMonths
}

func GetMonthsBetween(begin, end time.Time) []time.Time {
	// Приводим начало к первому дню месяца
	current := time.Date(begin.Year(), begin.Month(), 1, 0, 0, 0, 0, begin.Location())

	// Приводим конец к последнему дню месяца и затем к первому дню следующего
	endMonth := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, end.Location())

	var months []time.Time

	// Пока текущий месяц не превысит конечный месяц
	for !current.After(endMonth) {
		months = append(months, current)
		// Переходим к следующему месяцу
		current = current.AddDate(0, 1, 0)
	}

	return months
}
