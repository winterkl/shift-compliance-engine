package planned_activity_subscriber

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

const pkgName = "planned_activity_subscriber"

type PetitionPlannedSubscriber struct {
	notifyRepo   iNotificationRepository
	notifier     domain.Notifier
	mailSender   domain.MailSender
	employeeRepo iEmployeeRepo
	clientDomain string
}

func New(
	notifyRepo iNotificationRepository,
	notifier domain.Notifier,
	mailSender domain.MailSender,
	employeeRepo iEmployeeRepo,
	clientDomain string,
) *PetitionPlannedSubscriber {
	return &PetitionPlannedSubscriber{
		notifyRepo:   notifyRepo,
		notifier:     notifier,
		mailSender:   mailSender,
		employeeRepo: employeeRepo,
		clientDomain: clientDomain,
	}
}

func (ps *PetitionPlannedSubscriber) OnWaitFeedbackPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnWaitFeedbackPlanned"

	url := event.Planned.GetUrl(ps.clientDomain)

	petition := event.Planned.TakePetition()

	// Если св подает за оператора, оповестим его
	if petition.Author.ID == employee_entity.RoleSv {
		notify := domain.NewNotificationWithParams(
			petition.Author.ID,
			domain.TypePetitionFeedbackWaited,
			domain.ParamsNotification{Url: url})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(petition.Author.ID, notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnProvideFeedbackPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnProvideFeedbackPlanned"

	petition := event.Planned.TakePetition()

	if petition.PerformerID == 0 {
		return nil
	}

	recipient := petition.PerformerID
	if recipient == event.EmployeeID {
		return nil
	}
	notify := domain.NewNotificationWithParams(
		recipient,
		domain.TypePetitionFeedbackProvided,
		domain.ParamsNotification{Url: event.Planned.GetUrl(ps.clientDomain)})

	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(recipient, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnWaitBossApprovedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnWaitBossApprovedPlanned"

	petition := event.Planned.TakePetition()

	subject := fmt.Sprintf("%d_%s", petition.ID, petition.Type.Title)

	url := event.Planned.GetUrl(ps.clientDomain)

	notify := domain.NewNotificationWithParams(
		petition.AuthorID,
		domain.TypePetitionBossApproveWaitedToAuthor,
		domain.ParamsNotification{Url: url})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(petition.AuthorID, notify)
	if err != nil {
		_ = error_utils.NewWrapLogError(pkgName, fnName, "sendWsNotification", err)
	}

	for _, rgID := range event.RecipientList {
		if rgID == event.EmployeeID {
			continue
		}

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
			_ = error_utils.NewWrapLogError(pkgName, fnName, "sendWsNotification", err)
		}

		// Отправить письмо
		recipientEmp, err := ps.employeeRepo.Get(ctx, rgID)
		if err == nil && recipientEmp.Email != "" {

			message := fmt.Sprintf("%v, требуется согласование для внесения запланированной деятельности: %v \n%s \n\nС уважением, \nВаш NXT WFM",
				recipientEmp.Fio,
				petition.ID,
				url,
			)

			_ = ps.mailSender.SendMail(message, subject, recipientEmp.Email)
		}
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnBossApprovedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnBossApprovedPlanned"

	petition := event.Planned.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient,
		domain.TypePetitionBossApproved,
		domain.ParamsNotification{Url: event.Planned.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(recipient, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnBossDeclinedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnBossDeclinedPlanned"

	petition := event.Planned.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient,
		domain.TypePetitionBossDeclined,
		domain.ParamsNotification{Url: event.Planned.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(recipient, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnWatcherAddedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnWatcherAddedPlanned"

	performer, err := ps.employeeRepo.Get(ctx, event.EmployeeID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	url := event.Planned.GetUrl(ps.clientDomain)

	petition := event.Planned.TakePetition()

	subject := fmt.Sprintf("%d_%s", petition.ID, petition.Type.Title)
	message := fmt.Sprintf("%s добавил Вас наблюдателем в заявку: %d \n%s \n\nС уважением,\nВаш NXT WFM",
		performer.Fio,
		petition.ID,
		url,
	)

	for ix := range event.RecipientList {
		if event.RecipientList[ix] == event.EmployeeID {
			continue
		}

		notify := domain.NewNotificationWithParams(
			event.RecipientList[ix],
			domain.TypePetitionWatcherAdded,
			domain.ParamsNotification{Url: event.Planned.GetUrl(ps.clientDomain)})
		notify, err = ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		_ = ps.sendWsNotification(event.RecipientList[ix], notify)

		// Отправить письмо
		recipientEmp, err := ps.employeeRepo.Get(ctx, event.RecipientList[ix])
		if err == nil && recipientEmp.Email != "" {
			_ = ps.mailSender.SendMail(message, subject, recipientEmp.Email)
		}
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) OnPerformerAssignedPlanned(ctx context.Context, event petition_event.PetitionPlannedEvent) error {

	const fnName = "OnPerformerAssignedPlanned"

	petition := event.Planned.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient, domain.TypePetitionPerformerAssigned,
		domain.ParamsNotification{Url: event.Planned.GetUrl(ps.clientDomain)})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	err = ps.sendWsNotification(recipient, notify)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PetitionPlannedSubscriber) sendWsNotification(recipient int, notify domain.Notification) error {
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
