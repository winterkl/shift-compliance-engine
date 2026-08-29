package models

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ViolationCodeStr = string

const (
	ViolationCodeShiftDuration   ViolationCodeStr = "shift_duration_exceeded"
	ViolationCodeInterShiftRest  ViolationCodeStr = "inter_shift_rest_too_short"
	ViolationCodeHoursPerWeek    ViolationCodeStr = "hours_per_week_exceeded"
	ViolationCodeContinuousRest  ViolationCodeStr = "continuous_rest_too_short"
	ViolationCodeOverHoursMonth  ViolationCodeStr = "over_hours_month_exceeded"
	ViolationCodeUnderHoursMonth ViolationCodeStr = "under_hours_month_exceeded"
)

var ViolationTitleMap = map[ViolationCodeStr]string{
	ViolationCodeShiftDuration:   "Продолжительность смены",
	ViolationCodeInterShiftRest:  "Межсменный отдых",
	ViolationCodeHoursPerWeek:    "Часов в неделю",
	ViolationCodeContinuousRest:  "Непрерывный отдых",
	ViolationCodeOverHoursMonth:  "Переработка за месяц",
	ViolationCodeUnderHoursMonth: "Недоработка за месяц",
}

// CheckRequest входные данные для запуска проверки ТК.
type CheckRequest struct {
	EmployeeID   int
	ProjectID    int
	IsTarget     bool
	ProjectRate  int
	PeriodFrom   time.Time
	PeriodTo     time.Time
	Shifts       []*WorkShift
	TargetShifts []*WorkShift
}

// NewCheckRequest создает запрос с обязательным полем EmployeeID, ProjectID.
func NewCheckRequest(employeeID, projectID int, isTarget bool) *CheckRequest {
	return &CheckRequest{
		EmployeeID: employeeID,
		ProjectID:  projectID,
		IsTarget:   isTarget,
	}
}

// WithProjectRate задает производственную ставку проекта (норма часов за месяц).
func (req *CheckRequest) WithProjectRate(hours int) *CheckRequest {
	req.ProjectRate = hours
	return req
}

// WithPeriod задает период проверки (опционально).
func (req *CheckRequest) WithPeriod(from, to time.Time) *CheckRequest {
	req.PeriodFrom = from
	req.PeriodTo = to
	return req
}

// AddShift добавляет смену.
func (req *CheckRequest) AddShift(day, beginAt, endAt time.Time) *CheckRequest {
	req.Shifts = append(req.Shifts, &WorkShift{
		Day:      day,
		BeginAt:  beginAt,
		EndAt:    endAt,
		IsTarget: false,
	})
	return req
}

// AddTargetShift добавляет целевую (изменяемую) смену.
func (req *CheckRequest) AddTargetShift(day, beginAt, endAt time.Time) *CheckRequest {
	req.TargetShifts = append(req.TargetShifts, &WorkShift{
		Day:      day,
		BeginAt:  beginAt,
		EndAt:    endAt,
		IsTarget: true,
	})
	return req
}

// WithShifts задает список смен целиком.
func (req *CheckRequest) WithShifts(shifts []*WorkShift) *CheckRequest {
	req.Shifts = append([]*WorkShift(nil), shifts...)
	return req
}

// WithTargetShifts задает список смен целиком.
func (req *CheckRequest) WithTargetShifts(shifts []*WorkShift) *CheckRequest {
	req.TargetShifts = append([]*WorkShift(nil), shifts...)
	return req
}

// Validate выполняет базовую валидацию запроса до бизнес-проверок.
func (req *CheckRequest) Validate() error {

	const (
		fieldEmployeeID   = "employee_id"
		fieldShiftBeginAt = "begin_at"
		fieldShiftEndAt   = "end_at"
	)

	if req.EmployeeID <= 0 {
		return &apperrors.IsRequired{Field: fieldEmployeeID}
	}

	if !req.PeriodFrom.IsZero() && !req.PeriodTo.IsZero() && req.PeriodTo.Before(req.PeriodFrom) {
		return &apperrors.BeginAfterEnd{Begin: req.PeriodFrom, End: req.PeriodTo}
	}

	for ix := range req.Shifts {
		if req.Shifts[ix].isEmptyShift() {
			continue
		}
		if req.Shifts[ix].BeginAt.IsZero() {
			return &apperrors.IsRequired{Field: fieldShiftBeginAt}
		}
		if req.Shifts[ix].EndAt.IsZero() {
			return &apperrors.IsRequired{Field: fieldShiftEndAt}
		}
		if !req.Shifts[ix].EndAt.After(req.Shifts[ix].BeginAt) {
			return &apperrors.BeginAfterEnd{Begin: req.PeriodFrom, End: req.PeriodTo}
		}
	}

	return nil
}

func (req *CheckRequest) PrepareShiftList() []*WorkShift {
	targetShiftList := mergeTargetShifts(req.Shifts, req.TargetShifts)
	filteredShift := filterFilledShifts(targetShiftList)
	return mergeAdjacentShifts(filteredShift)
}

// WorkShift минимальная модель смены для движка проверок.
type WorkShift struct {
	Day     time.Time
	BeginAt time.Time
	EndAt   time.Time
	// IsTarget = true для изменяемых смен в заявке.
	// Если ни одна смена не отмечена, движок работает в режиме графика.
	IsTarget bool
}

// shiftHours фактическая длительность смены в часах.
func (ws *WorkShift) shiftHours() float64 {
	if !ws.EndAt.After(ws.BeginAt) {
		return 0
	}

	return ws.EndAt.Sub(ws.BeginAt).Hours()
}

// shiftHours длительность смены в часах в рамках периода.
func (ws *WorkShift) shiftHoursInWindow(from, to time.Time) float64 {
	beginAt := ws.BeginAt
	endAt := ws.EndAt

	if beginAt.Before(from) {
		beginAt = from
	}
	if endAt.After(to) {
		endAt = to
	}
	if !endAt.After(beginAt) {
		return 0
	}

	return endAt.Sub(beginAt).Hours()
}

func (ws *WorkShift) isEmptyShift() bool {
	return ws.BeginAt.IsZero() && ws.EndAt.IsZero()
}

func (ws *WorkShift) clone() *WorkShift {
	day := ws.Day
	if day.IsZero() {
		day = time_utils.DayStart(ws.BeginAt)
	}

	return &WorkShift{
		Day:      day,
		BeginAt:  ws.BeginAt,
		EndAt:    ws.EndAt,
		IsTarget: ws.IsTarget,
	}
}

// sumShiftHours суммарная длительность списка смен в часах.
func sumShiftHours(shifts []*WorkShift) float64 {
	total := 0.0
	for ix := range shifts {
		total += shifts[ix].shiftHours()
	}

	return math.Ceil(total)
}

// sumShiftHours суммарная длительность списка смен в часах в рамках периода.
func sumShiftHoursInWindow(shifts []*WorkShift, from, to time.Time) float64 {
	total := 0.0
	for ix := range shifts {
		total += shifts[ix].shiftHoursInWindow(from, to)
	}

	return math.Ceil(total)
}

// filterShiftsByWindow возвращает смены, которые пересекаются с окном [from, to]
func filterShiftsByWindow(shifts []*WorkShift, from, to time.Time) []*WorkShift {
	list := make([]*WorkShift, 0, len(shifts))
	for ix := range shifts {
		if !shifts[ix].BeginAt.After(to) && !shifts[ix].EndAt.Before(from) {
			list = append(list, shifts[ix])
		}
	}

	return list
}

// filterFilledShifts фильтрует список смен, убирая пустые
func filterFilledShifts(shifts []*WorkShift) []*WorkShift {
	list := make([]*WorkShift, 0, len(shifts))
	for ix := range shifts {
		if shifts[ix].isEmptyShift() {
			continue
		}
		list = append(list, shifts[ix])
	}

	return list
}

// mergeTargetShifts заменяет дни в списке смена на целевые.
func mergeTargetShifts(shifts, targetShifts []*WorkShift) []*WorkShift {
	targetByDay := make(map[string][]*WorkShift, len(targetShifts))
	for ix := range targetShifts {
		dayKey := shiftDayKey(targetShifts[ix])
		targetByDay[dayKey] = append(targetByDay[dayKey], targetShifts[ix])
	}

	replacedDays := make(map[string]struct{}, len(targetByDay))
	mergedShifts := make([]*WorkShift, 0, len(shifts)+len(targetShifts))

	for ix := range shifts {
		dayKey := shiftDayKey(shifts[ix])
		targets, hasTarget := targetByDay[dayKey]
		if !hasTarget {
			mergedShifts = append(mergedShifts, shifts[ix])
			continue
		}

		if _, replaced := replacedDays[dayKey]; replaced {
			continue
		}

		mergedShifts = append(mergedShifts, targets...)
		replacedDays[dayKey] = struct{}{}
	}

	var missing []*WorkShift
	for dayKey, targets := range targetByDay {
		if _, replaced := replacedDays[dayKey]; !replaced {
			missing = append(missing, targets...)
		}
	}

	mergedShifts = append(mergedShifts, missing...)

	sort.SliceStable(mergedShifts, func(i, j int) bool {
		return shiftDayKey(mergedShifts[i]) < shiftDayKey(mergedShifts[j])
	})

	return mergedShifts
}

func shiftDayKey(shift *WorkShift) string {
	day := shift.Day
	if day.IsZero() {
		day = time_utils.DayStart(shift.BeginAt)
	}

	year, month, dayNum := day.Date()
	return fmt.Sprintf("%04d-%02d-%02d", year, month, dayNum)
}

// mergeAdjacentShifts склеивает соседние (end == begin) и пересекающиеся смены в одну.
func mergeAdjacentShifts(shifts []*WorkShift) []*WorkShift {
	if len(shifts) == 0 {
		return []*WorkShift{}
	}

	sortedShifts := append([]*WorkShift(nil), shifts...)
	sort.Slice(sortedShifts, func(i, j int) bool {
		if sortedShifts[i].BeginAt.Equal(sortedShifts[j].BeginAt) {
			return sortedShifts[i].EndAt.Before(sortedShifts[j].EndAt)
		}
		return sortedShifts[i].BeginAt.Before(sortedShifts[j].BeginAt)
	})

	mergedShifts := make([]*WorkShift, 0, len(sortedShifts))
	current := sortedShifts[0].clone()

	for ix := 1; ix < len(sortedShifts); ix++ {
		next := sortedShifts[ix]

		// Если следующая смена начинается не позже окончания текущей —
		// считаем это одним непрерывным рабочим интервалом.
		if !next.BeginAt.After(current.EndAt) {
			if next.EndAt.After(current.EndAt) {
				current.EndAt = next.EndAt
			}
			current.IsTarget = current.IsTarget || next.IsTarget
			continue
		}

		mergedShifts = append(mergedShifts, current)
		current = next.clone()
	}

	mergedShifts = append(mergedShifts, current)
	return mergedShifts
}

// CalendarWeekBucket агрегаты по календарной неделе.
type CalendarWeekBucket struct {
	Start          time.Time
	End            time.Time
	Shifts         []*WorkShift
	TotalHours     float64
	LongestRestGap time.Duration
}

// CalendarMonthBucket агрегаты по календарному месяцу.
type CalendarMonthBucket struct {
	Start      time.Time
	End        time.Time
	Shifts     []*WorkShift
	TotalHours float64
}

// CalendarContext предрасчитанные календарные срезы для правил.
type CalendarContext struct {
	PeriodFrom     time.Time
	PeriodTo       time.Time
	PeriodLessWeek bool
	SortedShifts   []*WorkShift
	WeekBuckets    []*CalendarWeekBucket
	MonthBuckets   []*CalendarMonthBucket
}

func (cc *CalendarContext) uniqueYears() []int {
	set := map[int]struct{}{}
	if cc != nil {
		set[cc.PeriodFrom.Year()] = struct{}{}
		set[cc.PeriodTo.Year()] = struct{}{}
	}

	years := make([]int, 0, len(set))
	for year := range set {
		years = append(years, year)
	}
	return years
}

// BuildCalendarContext готовит отсортированные смены и календарные срезы для правил.
func BuildCalendarContext(req *CheckRequest, shifts []*WorkShift) *CalendarContext {
	sortedShifts := append([]*WorkShift(nil), shifts...)
	sort.Slice(sortedShifts, func(i, j int) bool {
		return sortedShifts[i].BeginAt.Before(sortedShifts[j].BeginAt)
	})

	periodFrom, periodTo := resolvePeriod(req, sortedShifts)
	if periodTo.Before(periodFrom) {
		periodTo = periodFrom
	}

	ctx := &CalendarContext{
		PeriodFrom:     periodFrom,
		PeriodTo:       periodTo,
		PeriodLessWeek: periodTo.Sub(periodFrom) < 7*24*time.Hour,
		SortedShifts:   sortedShifts,
	}
	ctx.WeekBuckets = buildWeekBuckets(ctx.PeriodFrom, ctx.PeriodTo, sortedShifts)
	ctx.MonthBuckets = buildMonthBuckets(ctx.PeriodFrom, ctx.PeriodTo, sortedShifts)

	return ctx
}

// resolvePeriod определяет период проверки.
// Если период не передан явно, берется минимальный интервал по сменам.
func resolvePeriod(req *CheckRequest, shifts []*WorkShift) (time.Time, time.Time) {
	if req != nil && !req.PeriodFrom.IsZero() && !req.PeriodTo.IsZero() {
		return req.PeriodFrom, req.PeriodTo
	}

	if len(shifts) == 0 {
		now := time.Now()
		return now, now
	}

	periodFrom := shifts[0].BeginAt
	periodTo := shifts[len(shifts)-1].EndAt
	if periodTo.IsZero() {
		periodTo = shifts[len(shifts)-1].BeginAt
	}

	return periodFrom, periodTo
}

// buildWeekBuckets строит календарные недели и суммарные часы по ним.
func buildWeekBuckets(periodFrom, periodTo time.Time, shifts []*WorkShift) []*CalendarWeekBucket {
	start := time_utils.StartOfWeek(periodFrom)
	finish := time_utils.EndOfWeek(periodTo)
	var buckets []*CalendarWeekBucket

	for cursor := start; !cursor.After(finish); cursor = cursor.AddDate(0, 0, 7) {
		weekEnd := cursor.AddDate(0, 0, 7).Add(-time.Nanosecond)
		bucket := &CalendarWeekBucket{
			Start:  cursor,
			End:    weekEnd,
			Shifts: filterShiftsByWindow(shifts, cursor, weekEnd),
		}
		bucket.TotalHours = sumShiftHoursInWindow(bucket.Shifts, cursor, weekEnd)
		buckets = append(buckets, bucket)
	}

	return buckets
}

// buildMonthBuckets строит календарные месяцы и суммарные часы по ним.
func buildMonthBuckets(periodFrom, periodTo time.Time, shifts []*WorkShift) []*CalendarMonthBucket {
	start := time_utils.FirstDayOfMonth(periodFrom)
	finish := time_utils.DayEnd(time_utils.LastDayOfMonth(periodTo))
	var buckets []*CalendarMonthBucket

	for cursor := start; !cursor.After(finish); cursor = cursor.AddDate(0, 1, 0) {
		monthEnd := time_utils.DayEnd(time_utils.LastDayOfMonth(cursor))
		bucket := &CalendarMonthBucket{
			Start:  cursor,
			End:    monthEnd,
			Shifts: filterShiftsByWindow(shifts, cursor, monthEnd),
		}
		bucket.TotalHours = sumShiftHoursInWindow(bucket.Shifts, cursor, monthEnd)
		buckets = append(buckets, bucket)
	}

	return buckets
}

// Violation единый формат нарушения, который возвращают правила.
type Violation struct {
	Code      ViolationCodeStr
	Norm      float64
	Violation float64
	IsCancel  bool
	Period    *ViolationPeriod
	// TODO: Костыль для отчёта
	Shift string
}

// ViolationPeriod период нарушения.
// Для точечных нарушений заполняется только Begin.
// Для нарушений по окну/периоду заполняются Begin и End.
type ViolationPeriod struct {
	Begin time.Time
	End   *time.Time
}

// NewViolation конструктор нарушения с обязательными полями.
func NewViolation(code ViolationCodeStr, norm, violation float64, isCancel bool, periodBegin time.Time, periodEnd *time.Time) *Violation {
	return &Violation{
		Code:      code,
		Norm:      norm,
		Violation: violation,
		IsCancel:  isCancel,
		Period: &ViolationPeriod{
			Begin: periodBegin,
			End:   periodEnd,
		},
	}
}

func (v *Violation) WithShift(begin, end time.Time) *Violation {
	v.Shift = fmt.Sprintf("%s-%s", begin.Format(time_utils.ShortTimeLayout), end.Format(time_utils.ShortTimeLayout))
	return v
}

func (v *Violation) GetTitle() string {
	title, ok := ViolationTitleMap[v.Code]
	if !ok {
		return "Нарушение ТК"
	}

	return title

}

func (v *Violation) GetDateStr() string {
	var dateStr string

	switch v.Code {
	case ViolationCodeShiftDuration:
		dateStr = fmt.Sprintf("%v", v.Period.Begin.Format(time_utils.DateLayout))
	case ViolationCodeInterShiftRest,
		ViolationCodeHoursPerWeek,
		ViolationCodeContinuousRest:
		dateStr = fmt.Sprintf("%v - %v", v.Period.Begin.Format(time_utils.DateLayout),
			v.Period.End.Format(time_utils.DateLayout))
	case ViolationCodeOverHoursMonth,
		ViolationCodeUnderHoursMonth:
		dateStr = time_utils.GetMonthTitleByDate(v.Period.Begin)
	}

	return dateStr
}

func monthKey(year, month int) string {
	return fmt.Sprintf("%04d-%02d", year, month)
}
