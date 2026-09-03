package apperrors

import "fmt"

type NotificationNotFound struct {
	ID int
}

func (e *NotificationNotFound) Error() string {
	return fmt.Sprintf("Уведомление с ID: %d не найдено", e.ID)
}

type NotificationOwner struct{}

func (e *NotificationOwner) Error() string {
	return "Невозможно отметить как прочитанное чужое уведомление"
}
