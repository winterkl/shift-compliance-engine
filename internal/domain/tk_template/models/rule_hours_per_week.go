package models

type HoursPerWeekRule struct{}

// NewHoursPerWeekRule правило "Часов в неделю".
func NewHoursPerWeekRule() *HoursPerWeekRule {
	return &HoursPerWeekRule{}
}

// Check ищет недели, где суммарные часы превышают лимит из ТК.
func (r *HoursPerWeekRule) Check(evalCtx *EvaluationContext) ([]*Violation, error) {
	if evalCtx == nil || evalCtx.Calendar == nil {
		return []*Violation{}, nil
	}
	if evalCtx.Calendar.PeriodLessWeek {
		return []*Violation{}, nil
	}
	if evalCtx.EffectiveSetting.HoursPerWeek == nil || *evalCtx.EffectiveSetting.HoursPerWeek <= 0 {
		return []*Violation{}, nil
	}

	violations := make([]*Violation, 0)
	for ix := range evalCtx.Calendar.WeekBuckets {
		bucket := evalCtx.Calendar.WeekBuckets[ix]
		limitHours := float64(*evalCtx.EffectiveSetting.HoursPerWeek)
		if bucket.TotalHours > limitHours {
			violations = append(violations, NewViolation(
				ViolationCodeHoursPerWeek,
				limitHours,
				bucket.TotalHours,
				false,
				bucket.Start,
				&bucket.End,
			))
		}
	}

	return violations, nil
}
