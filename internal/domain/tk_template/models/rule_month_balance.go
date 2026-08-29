package models

import (
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type MonthBalanceRule struct{}

func NewMonthBalanceRule() *MonthBalanceRule {
	return &MonthBalanceRule{}
}

func (r *MonthBalanceRule) Check(evalCtx *EvaluationContext) ([]*Violation, error) {
	if evalCtx == nil {
		return []*Violation{}, nil
	}
	if evalCtx.Calendar == nil || len(evalCtx.Calendar.MonthBuckets) == 0 || len(evalCtx.MonthBalanceLimits) == 0 {
		return []*Violation{}, nil
	}
	if evalCtx.ProductionRate <= 0 {
		return []*Violation{}, nil
	}

	violations := make([]*Violation, 0)
	for ix := range evalCtx.Calendar.MonthBuckets {
		bucket := evalCtx.Calendar.MonthBuckets[ix]
		if !isFullMonthInRequest(evalCtx.Request, bucket) {
			continue
		}

		year, month, _ := bucket.Start.Date()
		key := monthKey(year, int(month))
		limit, ok := evalCtx.MonthBalanceLimits[key]
		if !ok || limit == nil {
			continue
		}

		actualWorkedHours := bucket.TotalHours

		if limit.OverHours != nil {
			upperBound := evalCtx.ProductionRate + float64(*limit.OverHours)
			if actualWorkedHours > upperBound {
				violations = append(violations, NewViolation(
					ViolationCodeOverHoursMonth,
					float64(*limit.OverHours),
					actualWorkedHours,
					false,
					bucket.Start,
					&bucket.End,
				))
			}
		}

		if limit.UnderHours != nil {
			lowerBound := evalCtx.ProductionRate - float64(*limit.UnderHours)
			if actualWorkedHours < lowerBound {
				violations = append(violations, NewViolation(
					ViolationCodeUnderHoursMonth,
					float64(*limit.UnderHours),
					actualWorkedHours,
					false,
					bucket.Start,
					&bucket.End,
				))
			}
		}
	}

	return violations, nil
}

func isFullMonthInRequest(req *CheckRequest, bucket *CalendarMonthBucket) bool {
	if req == nil || req.PeriodFrom.IsZero() || req.PeriodTo.IsZero() {
		return false
	}

	reqFrom := time_utils.DayStart(req.PeriodFrom)
	reqTo := time_utils.DayEnd(req.PeriodTo)
	bucketFrom := time_utils.DayStart(bucket.Start)
	bucketTo := time_utils.DayEnd(bucket.End)

	return !reqFrom.After(bucketFrom) && !reqTo.Before(bucketTo)
}
