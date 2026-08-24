package date

type PeriodFourWeekRequired struct{}

func (p *PeriodFourWeekRequired) Error() string {
	return "Период должен быть равен 4-ем неделям."
}

type PeriodMustBeginOnMonday struct{}

func (p *PeriodMustBeginOnMonday) Error() string {
	return "Период должен начинаться с понедельника."
}

type PeriodIsEmpty struct{}

func (p *PeriodIsEmpty) Error() string {
	return "Период не задан, или одна из его частей отсутствует."
}
