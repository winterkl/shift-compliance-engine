package exchange_shift_subscriber

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/dto"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

const pkgName = "exchange_shift_subscriber"

type PetitionExchangeShiftSubscriber struct {
	notifyRepo   iNotificationRepository
	notifier     domain.Notifier
	mailSender   domain.MailSender
	employeeRepo iEmployeeRepo
	petitionRepo iPetitionRepo
	clientDomain string
}

func New(
	notifyRepo iNotificationRepository,
	notifier domain.Notifier,
	mailSender domain.MailSender,
	employeeRepo iEmployeeRepo,
	petitionRepo iPetitionRepo,
	clientDomain string,
) *PetitionExchangeShiftSubscriber {
	return &PetitionExchangeShiftSubscriber{
		notifyRepo:   notifyRepo,
		notifier:     notifier,
		mailSender:   mailSender,
		employeeRepo: employeeRepo,
		petitionRepo: petitionRepo,
		clientDomain: clientDomain,
	}
}

func (ps *PetitionExchangeShiftSubscriber) OnCanceledExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnCanceledExchange"

	petition := event.ExchangeShift.TakePetition()

	notify := domain.NewNotificationWithParams(
		petition.AuthorID,
		domain.TypeExchangeCancel,
		domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	_ = ps.sendWsNotification(petition.AuthorID, notify)

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnDeclinedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnDeclinedExchange"

	recipientIDs := []int{event.ExchangeShift.Operator.ID}
	for ix := range recipientIDs {
		notify := domain.NewNotificationWithParams(
			recipientIDs[ix],
			domain.TypePetitionDeclined,
			domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(recipientIDs[ix], notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnApprovedCorrection"

	recipientIDs := []int{event.ExchangeShift.OperatorID}
	acceptedShift := event.ExchangeShift.GetExchangeParticipantAcceptedShift()
	if acceptedShift != nil {
		recipientIDs = append(recipientIDs, acceptedShift.EmployeeID)
	}

	for ix := range recipientIDs {
		notify := domain.NewNotificationWithParams(
			recipientIDs[ix],
			domain.TypePetitionApproved,
			domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(recipientIDs[ix], notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnCommentCreatedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnCommentCreatedCorrection"

	recipients := []int{event.ExchangeShift.Petition.Author.ID, event.ExchangeShift.Operator.ID}
	if event.ExchangeShift.Petition.Performer != nil {
		recipients = append(recipients, event.ExchangeShift.Petition.Performer.ID)
	}

	for _, recipient := range recipients {
		if recipient == event.EmployeeID {
			continue
		}

		notify := domain.NewNotificationWithParams(
			recipient,
			domain.TypePetitionCommentAdded,
			domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(recipient, notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnParticipateExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnParticipateExchange"

	notify := domain.NewNotificationWithParams(
		event.ExchangeShift.Petition.AuthorID,
		domain.TypeExchangeParticipate,
		domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(event.ExchangeShift.Petition.AuthorID, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnParticipateRefuseExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnParticipateRefuseExchange"

	notify := domain.NewNotificationWithParams(
		event.EmployeeID,
		domain.TypeRefuseExchangeParticipate,
		domain.ParamsNotification{Url: event.ExchangeShift.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(event.EmployeeID, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnParticipateWaitBossApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnWaitBossApproved"

	operatorShift := event.ExchangeShift.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return nil
	}

	url := event.ExchangeShift.GetUrl(ps.clientDomain)

	// Отправка уведомления, что отклик принят
	notify := domain.NewNotificationWithParams(
		operatorShift.EmployeeID,
		domain.TypeAcceptedExchangeParticipate,
		domain.ParamsNotification{Url: url})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(operatorShift.EmployeeID, notify)
	if err != nil {
		return err
	}
	// Отправка уведомления оператору, что заявка отправлена на согласование
	notify = domain.NewNotificationWithParams(
		operatorShift.EmployeeID,
		domain.TypePetitionBossApproveWaitedToAuthor,
		domain.ParamsNotification{Url: url})
	notify, err = ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(operatorShift.EmployeeID, notify)
	if err != nil {
		return err
	}

	// Отправляем уведомление всем откликнувшимся
	for ix := range event.RecipientList {
		notify = domain.NewNotificationWithParams(
			event.RecipientList[ix],
			domain.TypeRefuseExchangeParticipate,
			domain.ParamsNotification{Url: url})
		notify, err = ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(event.RecipientList[ix], notify)
		if err != nil {
			return err
		}
	}

	authorShift := event.ExchangeShift.GetAuthorExchangeShift()
	if authorShift == nil {
		return nil
	}

	// Отправка уведомления автору, что заявка отправлена на согласование
	notify = domain.NewNotificationWithParams(
		authorShift.EmployeeID,
		domain.TypePetitionBossApproveWaitedToAuthor,
		domain.ParamsNotification{Url: url})
	notify, err = ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(authorShift.EmployeeID, notify)
	if err != nil {
		return err
	}

	petition := event.ExchangeShift.TakePetition()

	subject := fmt.Sprintf("%d_%s_%s",
		petition.ID,
		petition.Type.Title,
		authorShift.Project.Title)

	message := fmt.Sprintf("Требуется согласование: %d_%s",
		petition.ID,
		authorShift.Project.Title)

	if authorShift.Project.ID != operatorShift.ProjectID {
		subject += fmt.Sprintf("_и_%s", operatorShift.Project.Title)
		message += fmt.Sprintf("_и_%s", operatorShift.Project.Title)
	}

	subject += fmt.Sprintf("_%s", petition.Author.Location.Title)
	message += fmt.Sprintf("_%s_%s_%s",
		petition.Author.Fio,
		operatorShift.Employee.Fio,
		petition.Author.Location.Title)

	if petition.Author.LocationID != operatorShift.Employee.LocationID {
		subject += fmt.Sprintf("_и_%s", operatorShift.Employee.Location.Title)
		message += fmt.Sprintf("_и_%s", operatorShift.Employee.Location.Title)
	}

	message += fmt.Sprintf(" \n%s \n\nС уважением, \nВаш NXT WFM", url)

	for _, rgID := range event.ExchangeShift.GetRgIDs() {

		notify = domain.NewNotificationWithParams(
			rgID,
			domain.TypePetitionBossApproveWaited,
			domain.ParamsNotification{Url: url})
		notify, err = ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(rgID, notify)
		if err != nil {
			return err
		}

		// Отправить письмо
		recipientEmp, err := ps.employeeRepo.Get(ctx, rgID)
		if err != nil {
			_ = error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
			continue
		}
		if recipientEmp.Email != "" {
			_ = ps.mailSender.SendMail(message, subject, recipientEmp.Email)
		}
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) OnParticipateApprovedExchange(ctx context.Context, event petition_event.PetitionExchangeShiftEvent) error {

	const fnName = "OnParticipateApprovedExchange"

	operatorShift := event.ExchangeShift.GetExchangeParticipantAcceptedShift()
	if operatorShift == nil {
		return nil
	}

	url := event.ExchangeShift.GetUrl(ps.clientDomain)

	notify := domain.NewNotificationWithParams(
		operatorShift.EmployeeID,
		domain.TypeAcceptedExchangeParticipate,
		domain.ParamsNotification{Url: url})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(operatorShift.EmployeeID, notify)
	if err != nil {
		return err
	}

	// Отправляем уведомление всем откликнувшимся
	for ix := range event.RecipientList {
		notify = domain.NewNotificationWithParams(
			event.RecipientList[ix],
			domain.TypeRefuseExchangeParticipate,
			domain.ParamsNotification{Url: url})
		notify, err = ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(event.RecipientList[ix], notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionExchangeShiftSubscriber) sendWsNotification(recipient int, notify domain.Notification) error {
	const fnName = "sendWsNotification"

	message, err := json.Marshal(domain.NewNotificationListItemResponse(notify))
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "Marshal", err)
	}
	err = ps.notifier.SendMessageJSON(strconv.Itoa(recipient), string(message))
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifier.SendMessageJSON", err)
	}

	return nil
}

// CancelExchangePetitionEvent отмена заявок/откликов на обмен сменами
func (ps *PetitionExchangeShiftSubscriber) CancelExchangePetitionEvent(ctx context.Context, employeeID int, days []time.Time) error {

	const fnName = "CancelExchangePetitionEvent"

	systemEmployee, err := ps.employeeRepo.Get(ctx, employeeID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	systemUser := &domain.UserIdentity{
		ID:     systemEmployee.ID,
		Login:  systemEmployee.Login,
		RoleID: systemEmployee.RoleID,
		FIO:    systemEmployee.Fio,
	}

	exchangeList, err := ps.petitionRepo.GetExchangeShiftList(ctx, &petition_exchange_shift_dto.GetExchangeShiftListRequest{
		StatusIDList: []int{
			petition_entity.StatusWaitingExchange,
			petition_entity.StatusWaitingBossApprove,
		},
		AuthorIDList: []int{employeeID},
		User:         systemUser,
	}, nil)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShiftList[exchangeList]", err)
	}
	participateExchangeList, err := ps.petitionRepo.GetExchangeShiftList(ctx, &petition_exchange_shift_dto.GetExchangeShiftListRequest{
		StatusIDList: []int{
			petition_entity.StatusWaitingExchange,
			petition_entity.StatusWaitingBossApprove,
		},
		IsExchangeParticipant: true,
		User:                  systemUser,
	}, nil)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShiftList[participateExchangeList]", err)
	}

	var updatePetitions = make([]*petition_entity.Petition, 0, len(exchangeList))
	for _, exchange := range exchangeList {
		authorDay := exchange.GetAuthorExchangeDay()
		if authorDay != nil {
			if slices.Contains(days, authorDay.Day) {
				// Отменяем заявку с резолюцией "Автору заявки был изменен согласованный график"
				exchange.SetTransitionParam(&petition_dto.TransitionRequest{
					PetitionID:   exchange.PetitionID,
					TransitionID: petition_models.Cancel,
					User:         systemUser,
				})

				exchange.Petition.AddComment(systemEmployee.ID, petition_models.CommentChangeDayAuthor)
				updatePetitions = append(updatePetitions, exchange.Petition)
			}
		}
	}

	var updateParticipants = make([]*petition_exchange_shift_entity.PetitionExchangeParticipants, 0, len(participateExchangeList))
	for _, participateExchange := range participateExchangeList {
		for _, part := range participateExchange.ExchangeParticipants {
			if part.ScheduleShift.EmployeeID == employeeID {
				if slices.Contains(days, part.ScheduleShift.Days[0].Day) {
					if part.StatusID == petition_exchange_shift_entity.AcceptedExchangeStatus {
						participateExchange.SetTransitionParam(&petition_dto.TransitionRequest{
							PetitionID:   participateExchange.PetitionID,
							TransitionID: petition_models.Cancel,
							User:         systemUser,
						})

						part.StatusID = petition_exchange_shift_entity.CancelExchangeStatus
						updateParticipants = append(updateParticipants, part)
						updatePetitions = append(updatePetitions, participateExchange.Petition)
						continue
					}
					participateExchange.Petition.AddComment(systemEmployee.ID, petition_models.CommentChangeDayParticipate)
					updatePetitions = append(updatePetitions, participateExchange.Petition)

					part.StatusID = petition_exchange_shift_entity.CancelExchangeStatus
					updateParticipants = append(updateParticipants, part)
				}
			}
		}
	}

	// Обновляем состояние откликов
	if len(updateParticipants) > 0 {
		if err = ps.petitionRepo.UpdateParticipants(ctx, updateParticipants); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "ss.exchangePetitionRepo.UpdateParticipants", err)
		}
	}
	// Обновляем состояние заявок
	if len(updatePetitions) > 0 {
		if err = ps.petitionRepo.BulkUpdatePetition(ctx, updatePetitions); err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "ss.petitionRepo.BulkUpdatePetition", err)
		}
	}

	return nil
}
