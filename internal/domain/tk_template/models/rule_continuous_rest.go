package models

import (
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ContinuousRestRule struct{}

func NewContinuousRestRule() *ContinuousRestRule {
	return &ContinuousRestRule{}
}

func (r *ContinuousRestRule) Check(evalCtx *EvaluationContext) ([]*Violation, error) {
	if evalCtx == nil || evalCtx.Calendar == nil {
		return []*Violation{}, nil
	}
	if evalCtx.Calendar.PeriodLessWeek {
		return []*Violation{}, nil
	}
	if evalCtx.EffectiveSetting.ContinuousRest == nil || *evalCtx.EffectiveSetting.ContinuousRest <= 0 {
		return []*Violation{}, nil
	}

	limit := time_utils.ToHourDuration(*evalCtx.EffectiveSetting.ContinuousRest)
	violations := make([]*Violation, 0)

	for ix := range evalCtx.Calendar.WeekBuckets {
		b := evalCtx.Calendar.WeekBuckets[ix]
		rests := continuousRests(b.Start, b.End, b.Shifts)
		if hasRestIntervalGE(limit, rests) {
			continue
		}
		maxRest := maxContinuousRest(b.Start, b.End, b.Shifts)
		violations = append(violations, NewViolation(
			ViolationCodeContinuousRest,
			limit.Hours(),
			maxRest.Hours(),
			false,
			b.Start,
			&b.End,
		))
	}

	return violations, nil
}

type restInterval struct {
	Begin    time.Time
	End      time.Time
	Duration time.Duration
}

func hasRestIntervalGE(limit time.Duration, intervals []*restInterval) bool {
	for ix := range intervals {
		if intervals[ix].Duration >= limit {
			return true
		}
	}

	return false
}

func continuousRests(windowStart, windowEnd time.Time, shifts []*WorkShift) []*restInterval {
	if windowEnd.Before(windowStart) {
		return []*restInterval{}
	}
	if len(shifts) == 0 {
		return []*restInterval{{
			Begin:    windowStart,
			End:      windowEnd,
			Duration: windowEnd.Sub(windowStart),
		}}
	}

	rests := make([]*restInterval, 0, len(shifts)+1)
	prevEnd := windowStart
	for ix := range shifts {
		shiftStart := shifts[ix].BeginAt
		shiftEnd := shifts[ix].EndAt
		if shiftStart.Before(windowStart) {
			shiftStart = windowStart
		}
		if shiftEnd.After(windowEnd) {
			shiftEnd = windowEnd
		}
		if !shiftEnd.After(shiftStart) {
			continue
		}

		if shiftStart.After(prevEnd) {
			rests = append(rests, &restInterval{
				Begin:    prevEnd,
				End:      shiftStart,
				Duration: shiftStart.Sub(prevEnd),
			})
		}
		if shiftEnd.After(prevEnd) {
			prevEnd = shiftEnd
		}
	}

	if windowEnd.After(prevEnd) {
		rests = append(rests, &restInterval{
			Begin:    prevEnd,
			End:      windowEnd,
			Duration: windowEnd.Sub(prevEnd),
		})
	}

	return rests
}

func maxContinuousRest(windowStart, windowEnd time.Time, shifts []*WorkShift) time.Duration {
	rests := continuousRests(windowStart, windowEnd, shifts)
	maxGap := time.Duration(0)
	for ix := range rests {
		if rests[ix].Duration > maxGap {
			maxGap = rests[ix].Duration
		}
	}

	return maxGap
}
