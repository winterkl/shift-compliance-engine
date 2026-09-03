package apperrors

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/winterkl/shift-compliance-engine/pkg/utils/converter"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type ReqDataIsTooLarge struct {
	Limit int64 `json:"limit"`
}

func (e *ReqDataIsTooLarge) MarshalJSON() ([]byte, error) {

	const code = "REQ_DATA_IS_TOO_LARGE"

	type Alias ReqDataIsTooLarge

	return json.Marshal(&struct {
		Code string `json:"code"`
		*Alias
	}{
		Code:  code,
		Alias: (*Alias)(e),
	})
}

func (e *ReqDataIsTooLarge) Error() string {
	return fmt.Sprintf("Размер переданных данных превышает допустимый лимит в %.2fМБ", converter.BytesToMegabytes(e.Limit))
}

type IsRequiredV2 struct {
	Fields []string
}

func (e *IsRequiredV2) Error() string {

	if len(e.Fields) > 1 {
		fields := make([]string, len(e.Fields))
		for ix, field := range e.Fields {
			fields[ix] = fmt.Sprintf("%q", field)
		}
		return fmt.Sprintf("Поля %s обязательны для заполнения", strings.Join(fields, ", "))
	}

	return fmt.Sprintf("Поле %q обязательно для заполнения", e.Fields[0])

}

func (e *IsRequiredV2) AddField(name string) {
	e.Fields = append(e.Fields, name)
}

func (e *IsRequiredV2) HasError() bool {
	return len(e.Fields) > 0
}

type IsRequired struct {
	Field string
}

func (e *IsRequired) Error() string {
	return fmt.Sprintf("Поле %q обязательно для заполнения", e.Field)
}

type IncorrectFormat struct {
	Field string
}

func (e *IncorrectFormat) Error() string {
	return fmt.Sprintf("Поле %q имеет некорректный формат", e.Field)
}

type InvalidValue struct {
	Field string
}

func (e *InvalidValue) Error() string {
	return fmt.Sprintf("Поле %q имеет некорректное значение", e.Field)
}

type BeginAfterEnd struct {
	Begin time.Time
	End   time.Time
}

func (e *BeginAfterEnd) Error() string {
	return fmt.Sprintf("Время окончания %s не может быть раньше времени начала %s", e.End.Format(time_utils.ShortTimeLayout), e.Begin.Format(time_utils.ShortTimeLayout))
}

type BeyondRange struct{}

func (e *BeyondRange) Error() string {
	return "Недопустимый диапазон дат: интервал не должен превышать один день"
}

type OutOfRange struct {
	Field    string
	Interval [2]float64
}

func (e *OutOfRange) Error() string {
	return fmt.Sprintf("Значение поля `%s` должно принадлежать интервалу [%v; %v]", e.Field, e.Interval[0], e.Interval[1])
}

type UnknownParamValue struct {
	Field string
	Value interface{}
}

func (e *UnknownParamValue) Error() string {
	return fmt.Sprintf("Задано неизвестное значение параметра `%s=%v`", e.Field, e.Value)
}

type InvalidPrecision struct {
	Field        string
	MaxPrecision int
}

func (e *InvalidPrecision) Error() string {
	return fmt.Sprintf("Поле %q: допустимо не более %d знаков после запятой", e.Field, e.MaxPrecision)
}

type UpdateDenied struct {
	Field string
}

func (e *UpdateDenied) Error() string {
	return fmt.Sprintf("Обновление поля %q запрещено", e.Field)
}

type UploadEmptyFile struct{}

func (e *UploadEmptyFile) Error() string {
	return "Загружен пустой файл"
}

type IncorrectLength struct {
	Field    string
	Interval [2]int
}

func (e *IncorrectLength) Error() string {
	return fmt.Sprintf("Длина %q должна принадлежать интервалу [%v; %v]", e.Field, e.Interval[0], e.Interval[1])
}

type RequestParametersNotSpecified struct{}

func (e *RequestParametersNotSpecified) Error() string {
	return "Не заданы параметры запроса"
}
