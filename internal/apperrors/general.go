package apperrors

import (
	"fmt"
)

type AccessDenied struct{}

func (e *AccessDenied) Error() string {
	return "Доступ запрещен"
}

type MinimumAllowedValueConstraint struct {
	Field      string
	AllowValue int
}

func (e *MinimumAllowedValueConstraint) Error() string {
	return fmt.Sprintf("Поле %q: минимальное допустимое значение = %v", e.Field, e.AllowValue)
}

type TimeIsNotMultiple struct {
	Time     string
	Required int
}

func (e *TimeIsNotMultiple) Error() string {
	return fmt.Sprintf("Время %q не кратно %v минутам", e.Time, e.Required)
}

type NotDataForExport struct{}

func (e *NotDataForExport) Error() string {
	return "Нет данных для экспорта"
}

type UndefinedGroupingType struct{}

func (e *UndefinedGroupingType) Error() string {
	return "Задан неизвестный тип группировки"
}

type ObjectAlreadyInUse struct {
	Name string
}

func (e *ObjectAlreadyInUse) Error() string {
	return fmt.Sprintf("%q используется, удалить невозможно", e.Name)
}
