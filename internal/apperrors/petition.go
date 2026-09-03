package apperrors

import (
	"fmt"
	"strings"
	"time"

	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

type PetitionNotFound struct {
	ID int
}

func (e *PetitionNotFound) Error() string {
	return fmt.Sprintf("Заявка с ID: %d не найдена", e.ID)
}

type PetitionAlreadyExist struct {
	BeginAt time.Time
	EndAt   time.Time
}

func (e *PetitionAlreadyExist) Error() string {
	return fmt.Sprintf("Уже существует заявка на период %s - %s",
		e.BeginAt.Format(time_utils.DateLayout),
		e.EndAt.Format(time_utils.DateLayout),
	)
}

type PetitionAlreadyExistDates struct {
	Dates []time.Time
}

func (e *PetitionAlreadyExistDates) Error() string {
	var strDates = make([]string, len(e.Dates))
	for ix := range e.Dates {
		strDates[ix] = e.Dates[ix].Format(time_utils.DateLayout)
	}
	return fmt.Sprintf("Уже существует заявка на указанные даты: %s", strings.Join(strDates, ","))
}

type PetitionIncorrectUpdate struct {
}

func (e *PetitionIncorrectUpdate) Error() string {
	return "Невозможно обновить заявку! Обратитесь к разработчикам"
}

type TransitionIncorrect struct {
}

func (e *TransitionIncorrect) Error() string {
	return "Отсутствует способ перехода заявки"
}

type TransitionStatusIncorrect struct {
	Status string
}

func (e *TransitionStatusIncorrect) Error() string {
	return fmt.Sprintf("Невозможно перейти в другое состояние из статуса: %s", e.Status)
}

type TransitionTypeIncorrect struct {
	Status string
	Type   string
}

func (e *TransitionTypeIncorrect) Error() string {
	return fmt.Sprintf("В заявке %s невозможно перейти в статус: %s", e.Type, e.Status)
}

type PetitionAccessDenied struct {
}

func (e *PetitionAccessDenied) Error() string {
	return fmt.Sprintf("Действие с заявкой запрещено")
}

type TransitionDataIncorrect struct {
	Name string
}

func (e *TransitionDataIncorrect) Error() string {
	return fmt.Sprintf("Требуется указать %s", e.Name)
}

type PetitionStatusNotFound struct {
	ID int
}

func (e *PetitionStatusNotFound) Error() string {
	return fmt.Sprintf("Статус заявки с ID: %d не найден", e.ID)
}

type PetitionCommentNotFound struct {
	ID int
}

func (e *PetitionCommentNotFound) Error() string {
	return fmt.Sprintf("Комментарий с ID: %d не найдена", e.ID)
}

type PetitionCommentEdit struct {
}

func (e *PetitionCommentEdit) Error() string {
	return "Редактирование комментария доступно только автору"
}

type PetitionExchangeEditShift struct {
}

func (e *PetitionExchangeEditShift) Error() string {
	return "Редактирование смен для заявки на обмен графиками невозможно"
}

type PetitionPlannedActivityEditShift struct {
}

func (e *PetitionPlannedActivityEditShift) Error() string {
	return "Редактирование смен для заявки запланированной деятельности невозможно"
}

type PetitionPlannedActivityEditPerformer struct {
}

func (e *PetitionPlannedActivityEditPerformer) Error() string {
	return "Редактирование планировщика для заявки запланированной деятельности невозможно"
}

type PetitionPlannedActivityEditEmployee struct {
}

func (e *PetitionPlannedActivityEditEmployee) Error() string {
	return "Редактирование оператора для заявки запланированной деятельности невозможно"
}

type PetitionResolutionClosed struct {
}

func (e *PetitionResolutionClosed) Error() string {
	return "Невозможно произвести действие для закрытой заявки"
}

type PetitionExchangeScheduleMaxDays struct {
	Max   int
	Count int
}

func (e *PetitionExchangeScheduleMaxDays) Error() string {
	return fmt.Sprintf("Можно выбрать для обмена не более %v дней, выбрано %v дней", e.Max, e.Count)
}

type PetitionExchangeScheduleNextDays struct {
	Next int
}

func (e *PetitionExchangeScheduleNextDays) Error() string {
	return fmt.Sprintf("Можно выбрать для обмена дни из ближайших %v дней", e.Next)
}

type PetitionExchangeScheduleHasNoShifts struct {
}

func (e *PetitionExchangeScheduleHasNoShifts) Error() string {
	return "Отсутствуют подходящие смены для обмена"
}

type PetitionExchangeIncorrectData struct {
}

func (e *PetitionExchangeIncorrectData) Error() string {
	return "Некорректные данные по графикам в заявке"
}

type PetitionExchangeNotEqualShifts struct {
}

func (e *PetitionExchangeNotEqualShifts) Error() string {
	return "График оператора в заявке отличается от текущего"
}

type PetitionOutOfDate struct {
}

func (e *PetitionOutOfDate) Error() string {
	return "Истек срок актуальности заявки"
}

type PetitionScheduleIntersect struct {
}

func (e *PetitionScheduleIntersect) Error() string {
	return "Рабочее время пересекается с уже заданным!"
}

type PetitionEditShiftCountDays struct {
	OriginalCount int
	NewCount      int
}

func (e *PetitionEditShiftCountDays) Error() string {
	return fmt.Sprintf("Текущее кол-во дней - %d, новое кол-во дней - %d, кол-во дней не может отличаться", e.OriginalCount, e.NewCount)
}

type PetitionExchangeEmptyShift struct {
}

func (e *PetitionExchangeEmptyShift) Error() string {
	return "Не задана смена оператора"
}

type PetitionIncorrectType struct {
}

func (e *PetitionIncorrectType) Error() string {
	return "Некорректный тип заявки"
}

type ProjectLinkExchangeIsNotAllowed struct {
}

func (e *ProjectLinkExchangeIsNotAllowed) Error() string {
	return "Обмен сменами между выбранными проектами запрещен, выберите другую дату"
}
