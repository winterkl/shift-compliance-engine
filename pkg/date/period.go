package date

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	app_errors "github.com/winterkl/shift-compliance-engine/internal/apperrors"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type Period struct {
	Begin time.Time `json:"begin" form:"begin" time_format:"02.01.2006" time_utc:"1" binding:"required"`
	End   time.Time `json:"end" form:"end" time_format:"02.01.2006" time_utc:"1"  binding:"required"`
}

func (p *Period) IsZero() bool {
	if p == nil {
		return true
	}
	return p.Begin.IsZero() && p.End.IsZero()
}

func (p Period) Contains(date time.Time) bool {
	return (date.After(p.Begin) || date.Equal(p.Begin)) &&
		(date.Before(p.End) || date.Equal(p.End))
}

func (p Period) Validate() error {

	const fieldPeriod = "period"

	if p.Begin.After(p.End) {
		return &app_errors.InvalidValue{
			Field: fieldPeriod,
		}
	}

	if p.Begin.IsZero() || p.End.IsZero() {
		return &PeriodIsEmpty{}
	}

	return nil
}

func (p Period) String() string {
	return p.Begin.Format(time_utils.DateLayout) + " - " + p.End.Format(time_utils.DateLayout)
}

func (p Period) DateTimeString() string {
	return p.Begin.Format(time_utils.ShortDateTimeLayout) + " - " + p.End.Format(time_utils.ShortDateTimeLayout)
}

func (p *Period) UnmarshalJSON(data []byte) error {

	// Создаем временную структуру для размаршалирования JSON
	var temp *struct {
		Begin string `json:"begin"`
		End   string `json:"end"`
	}

	// Размаршалируем JSON во временную структуру
	err := json.Unmarshal(data, &temp)
	if err != nil {
		return err
	}

	// Преобразуем строки с датами в формате "dd.mm.yyyy" в тип time.Time
	p.Begin, err = time.ParseInLocation(time_utils.DateLayout, temp.Begin, time.UTC)
	if err != nil {
		return fmt.Errorf("ошибка при размаршалировании начальной даты: %w", err)
	}

	p.End, err = time.ParseInLocation(time_utils.DateLayout, temp.End, time.UTC)
	if err != nil {
		return fmt.Errorf("ошибка при размаршалировании конечной даты: %w", err)
	}

	return nil
}

// SetStartDateToStartDay - Установить начало дня для Period.Begin
func (p *Period) SetStartDateToStartDay() {
	p.Begin = p.Begin.Truncate(time.Hour * 24)
}

// SetEndDateToEndDay - Установить конец дня для Period.End
func (p *Period) SetEndDateToEndDay() {
	p.End = time.Date(p.End.Year(), p.End.Month(),
		p.End.Day(), 23, 59, 59, 0, time.UTC)
}

// GetStartDateToStartDay - Установить начало дня для Period.Begin
func (p *Period) GetStartDateToStartDay() time.Time {
	return p.Begin.Truncate(time.Hour * 24)
}

// GetEndDateToEndDay - Установить конец дня для Period.End
func (p *Period) GetEndDateToEndDay() time.Time {
	return time.Date(p.End.Year(), p.End.Month(),
		p.End.Day(), 23, 59, 59, 0, time.UTC)
}

func (p *Period) GetDurationDays() int {
	diff := p.End.Sub(p.Begin)
	days := int(diff.Hours() / 24)
	return days
}

// GetErrIfNotEqualFourWeeks - Если период не равен 4-ем неделям
func (p *Period) GetErrIfNotEqualFourWeeks() error {
	if p.End.Sub(p.Begin).Hours()/24 != 27 {
		return &PeriodFourWeekRequired{}
	}
	return nil
}

// GetErrIfNotStartOnMonday - Если период начинается не с понедельника
func (p *Period) GetErrIfNotStartOnMonday() error {
	if p.Begin.Weekday() != time.Monday {
		return &PeriodMustBeginOnMonday{}
	}
	return nil
}

// IsTimesCorrect - Если период не кратен multiplicity
func (p *Period) IsTimesCorrect(multiplicity int) error {
	if p.Begin.Minute()%multiplicity != 0 {
		return &app_errors.TimeIsNotMultiple{Time: p.Begin.Format(time_utils.ShortDateTimeLayout), Required: multiplicity}
	}
	if p.End.Minute()%multiplicity != 0 {
		return &app_errors.TimeIsNotMultiple{Time: p.End.Format(time_utils.ShortDateTimeLayout), Required: multiplicity}
	}

	return nil
}

// IntervalPerYearMonth Получить года и месяцы, которые затрагивает период
func (p *Period) IntervalPerYearMonth() map[int][]Month {
	result := make(map[int][]Month)
	current := p.Begin
	for !current.After(p.End) {
		if _, ok := result[current.Year()]; !ok {
			result[current.Year()] = []Month{int(current.Month())}
		} else {
			if !slices.Contains(result[current.Year()], int(current.Month())) {
				result[current.Year()] = append(result[current.Year()], int(current.Month()))
			}
		}
		current = current.AddDate(0, 0, 1)
	}

	return result
}
