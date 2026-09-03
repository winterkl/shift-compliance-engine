package apperrors

import (
	"fmt"
	"strings"
	"time"
)

type TKTemplateTypeNotFound struct{}

func (e *TKTemplateTypeNotFound) Error() string {
	return "Шаблон ТК не найден"
}

type TKTemplateTypeAlreadyExists struct {
	Title string
}

func (e *TKTemplateTypeAlreadyExists) Error() string {
	return fmt.Sprintf("Шаблон ТК: %s уже существует", e.Title)
}

type TKViolationPetitionCreate struct {
	Fields []string
}

func (e *TKViolationPetitionCreate) Error() string {
	fields := make([]string, 0, len(e.Fields))
	existFields := make(map[string]struct{}, len(e.Fields))
	for ix := range e.Fields {
		if _, ok := existFields[e.Fields[ix]]; ok {
			continue
		}
		fields = append(fields, e.Fields[ix])
		existFields[e.Fields[ix]] = struct{}{}
	}

	return fmt.Sprintf("Заявку невозможно создать. Причина: %s. Исправьте данные согласно ТК", strings.Join(fields, ", "))
}

func (e *TKViolationPetitionCreate) AddField(name string) {
	e.Fields = append(e.Fields, name)
}

func (e *TKViolationPetitionCreate) HasError() bool {
	return len(e.Fields) > 0
}

type PlannedVacationPetitionCreate struct {
	Fields []string
}

func (e *PlannedVacationPetitionCreate) AddField(date time.Time) {
	e.Fields = append(e.Fields, date.Format("02.01.2006"))
}

func (e *PlannedVacationPetitionCreate) HasError() bool {
	return len(e.Fields) > 0
}

func (e *PlannedVacationPetitionCreate) Error() string {
	return fmt.Sprintf("Даты: %s входят в запланированный отпуск. Для изменения периода отпуска обратитесь к планировщику.", strings.Join(e.Fields, ", "))
}
