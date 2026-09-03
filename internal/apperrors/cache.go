package apperrors

import "fmt"

type KeyNotFound struct {
	Key string
}

func (e *KeyNotFound) Error() string {
	return fmt.Sprintf("Ключ %q не найден в кеше", e.Key)
}
