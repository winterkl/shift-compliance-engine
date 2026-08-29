package models

type ShiftDurationRule struct{}

// NewShiftDurationRule правило "Продолжительность смены".
func NewShiftDurationRule() *ShiftDurationRule {
	return &ShiftDurationRule{}
}

// Check ищет все смены, где фактическая длительность превышает лимит ТК.
func (r *ShiftDurationRule) Check(evalCtx *EvaluationContext) ([]*Violation, error) {
	if evalCtx == nil {
		return []*Violation{}, nil
	}
	if evalCtx.EffectiveSetting.ShiftDuration == nil || *evalCtx.EffectiveSetting.ShiftDuration <= 0 {
		return []*Violation{}, nil
	}

	violations := make([]*Violation, 0, len(evalCtx.Shifts))
	targetMode := evalCtx.TargetMode
	for ix := range evalCtx.Shifts {
		if evalCtx.Shifts[ix].isEmptyShift() {
			continue
		}
		if targetMode && !evalCtx.Shifts[ix].IsTarget {
			continue
		}
		actualHours := evalCtx.Shifts[ix].shiftHours()
		limitHours := float64(*evalCtx.EffectiveSetting.ShiftDuration)
		if actualHours > limitHours {
			violations = append(violations, NewViolation(
				ViolationCodeShiftDuration,
				limitHours,
				actualHours,
				evalCtx.EffectiveSetting.IsCancelShiftDuration,
				evalCtx.Shifts[ix].Day,
				nil,
			).
				// TODO: Костыль для отчёта
				WithShift(evalCtx.Shifts[ix].BeginAt, evalCtx.Shifts[ix].EndAt))
		}
	}

	return violations, nil
}
