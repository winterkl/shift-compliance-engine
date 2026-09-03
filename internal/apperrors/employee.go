package apperrors

import "fmt"

type EmployeeNotFound struct {
	ID    int
	Login string
}

func (e *EmployeeNotFound) Error() string {

	if e.Login != "" {
		return fmt.Sprintf("Сотрудник: %s не найден", e.Login)
	}
	if e.ID != 0 {
		return fmt.Sprintf("Сотрудник с ID: %d не найден", e.ID)
	}

	return "Сотрудник не найден"
}

type EmployeeAlreadyExists struct {
	Login string
}

func (e *EmployeeAlreadyExists) Error() string {
	return fmt.Sprintf("Сотрудник: %s уже существует", e.Login)
}

type EmployeeConstraint struct {
	Login string
}

func (e *EmployeeConstraint) Error() string {
	return fmt.Sprintf("Роль, группа, площадка, статус или должность для сотрудника: %s не существует", e.Login)
}

type EmployeeLocationAlreadyExists struct {
	Title string
}

func (e *EmployeeLocationAlreadyExists) Error() string {
	return fmt.Sprintf("Площадка: %s уже существует", e.Title)
}

type TimeZoneNotExist struct {
	ID int
}

func (e *TimeZoneNotExist) Error() string {
	return fmt.Sprintf("Тайм-зона с ID: %d не найдена", e.ID)
}

type EmployeeLocationNotFound struct {
	ID    int
	Title string
}

func (e *EmployeeLocationNotFound) Error() string {

	if e.Title != "" {
		return fmt.Sprintf("Площадка: %s не найдена", e.Title)
	}
	if e.ID != 0 {
		return fmt.Sprintf("Площадка с ID: %d не найдена", e.ID)
	}
	return "Площадка не найдена"
}

type EmployeePostNotFound struct {
	ID    int
	Title string
}

func (e *EmployeePostNotFound) Error() string {

	if e.Title != "" {
		return fmt.Sprintf("Должность: %s не найдена", e.Title)
	}
	if e.ID != 0 {
		return fmt.Sprintf("Должность с ID: %d не найдена", e.ID)
	}

	return "Должность не найдена"
}

type EmployeePostAlreadyExists struct {
	Title string
}

func (e *EmployeePostAlreadyExists) Error() string {
	return fmt.Sprintf("Должность: %s уже существует", e.Title)
}

type EmployeeStatusNotFound struct {
	Title string
}

func (e *EmployeeStatusNotFound) Error() string {

	if e.Title != "" {
		return fmt.Sprintf("Статус: %s не найден", e.Title)
	}

	return "Статус не найден"
}

type ProductionRateValue struct {
	Value string
}

func (e *ProductionRateValue) Error() string {
	return fmt.Sprintf("Некорректно внесено значение ставки: %s", e.Value)
}

type ProductionRateFile struct {
	Text string
}

func (e *ProductionRateFile) Error() string {
	return fmt.Sprintf("Некорректный формат файла: %s", e.Text)
}

type EmployeeRoleNotFound struct {
	Title string
}

func (e *EmployeeRoleNotFound) Error() string {

	if e.Title != "" {
		return fmt.Sprintf("Роль: %s не найдена", e.Title)
	}
	return "Роль не найдена"
}

type EmployeeVacationNotifyEmailIsEmpty struct{}

func (e *EmployeeVacationNotifyEmailIsEmpty) Error() string {
	return "Необходимо указать электронную почту"
}
