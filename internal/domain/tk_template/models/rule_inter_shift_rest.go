package models

import (
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type InterShiftRestRule struct{}

// NewInterShiftRestRule правило "Межсменный отдых".
func NewInterShiftRestRule() *InterShiftRestRule {
	return &InterShiftRestRule{}
}

// Check ищет нарушения минимального межсменного отдыха.
func (r *InterShiftRestRule) Check(evalCtx *EvaluationContext) ([]*Violation, error) {
	if evalCtx == nil || evalCtx.Calendar == nil {
		return []*Violation{}, nil
	}
	if evalCtx.EffectiveSetting.InterShiftRest == nil || *evalCtx.EffectiveSetting.InterShiftRest <= 0 {
		return []*Violation{}, nil
	}

	limit := time_utils.ToHourDuration(*evalCtx.EffectiveSetting.InterShiftRest)
	if evalCtx.Calendar.PeriodLessWeek {
		return r.checkShifts(limit, evalCtx.EffectiveSetting.IsCancelInterShiftRest, evalCtx.Calendar.SortedShifts, evalCtx.TargetMode)
	}

	violations := make([]*Violation, 0)
	for ix := range evalCtx.Calendar.WeekBuckets {
		weekViolations, err := r.checkShifts(limit, evalCtx.EffectiveSetting.IsCancelInterShiftRest, evalCtx.Calendar.WeekBuckets[ix].Shifts, evalCtx.TargetMode)
		if err != nil {
			return nil, err
		}
		if len(weekViolations) > 0 {
			violations = append(violations, weekViolations...)
		}
	}

	return violations, nil
}

// checkShifts проверяет соседние смены и формирует нарушения по короткому отдыху.
func (r *InterShiftRestRule) checkShifts(limit time.Duration, isCancel bool, shifts []*WorkShift, targetMode bool) ([]*Violation, error) {
	if len(shifts) < 2 {
		return []*Violation{}, nil
	}

	violations := make([]*Violation, 0)
	for ix := 1; ix < len(shifts); ix++ {
		prev := shifts[ix-1]
		next := shifts[ix]
		if targetMode && !prev.IsTarget && !next.IsTarget {
			continue
		}

		rest := next.BeginAt.Sub(prev.EndAt)
		if rest < limit {
			begin := prev.Day
			if begin.IsZero() {
				begin = time_utils.DayStart(prev.BeginAt)
			}
			end := next.Day
			if end.IsZero() {
				end = time_utils.DayStart(next.BeginAt)
			}

			violations = append(violations, NewViolation(
				ViolationCodeInterShiftRest,
				limit.Hours(),
				rest.Hours(),
				isCancel,
				begin,
				&end,
			))
		}
	}

	return violations, nil
}
