package apperrors

import "fmt"

type InvalidFileType struct {
	Extension string
}

func (e *InvalidFileType) Error() string {
	return fmt.Sprintf("Неверное расширение файла %q", e.Extension)
}

type IncorrectFileFormat struct {
	Text string
}

func (e *IncorrectFileFormat) Error() string {
	return fmt.Sprintf("Некорректный формат файла: %s", e.Text)
}

type InvalidAttachment struct {
	Field string
}

func (e *InvalidAttachment) Error() string {
	return fmt.Sprintf("Ошибка при обработке вложения в поле %s: файл поврежден или имеет неверную структуру", e.Field)
}
