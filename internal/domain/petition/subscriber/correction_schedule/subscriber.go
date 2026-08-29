package correction_schedule_subscriber

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/winterkl/shift-compliance-engine/internal/domain"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

const pkgName = "correction_schedule_subscriber"

type PetitionCorrectionScheduleSubscriber struct {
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
) *PetitionCorrectionScheduleSubscriber {
	return &PetitionCorrectionScheduleSubscriber{
		notifyRepo:   notifyRepo,
		notifier:     notifier,
		mailSender:   mailSender,
		employeeRepo: employeeRepo,
		clientDomain: clientDomain,
	}
}

func (ps *PetitionCorrectionScheduleSubscriber) OnDeclinedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnDeclinedCorrection"

	recipientIDs := []int{event.CorrectionSchedule.Operator.ID}
	for ix := range recipientIDs {
		notify := domain.NewNotificationWithParams(
			recipientIDs[ix],
			domain.TypePetitionDeclined,
			domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) OnWaitFeedbackCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnWaitFeedbackCorrection"

	operator := event.CorrectionSchedule.OperatorID

	url := event.CorrectionSchedule.GetUrl(ps.clientDomain)

	if operator != 0 {
		notify := domain.NewNotificationWithParams(
			operator,
			domain.TypePetitionFeedbackWaited,
			domain.ParamsNotification{Url: url})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(operator, notify)
		if err != nil {
			return err
		}
	}

	petition := event.CorrectionSchedule.TakePetition()

	// Если св подает за оператора, оповестим его тоже
	if operator != petition.Author.ID {
		notify := domain.NewNotificationWithParams(
			petition.Author.ID,
			domain.TypePetitionFeedbackWaited,
			domain.ParamsNotification{Url: url})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		err = ps.sendWsNotification(operator, notify)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ps *PetitionCorrectionScheduleSubscriber) OnProvideFeedbackCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnProvideFeedbackCorrection"

	petition := event.CorrectionSchedule.TakePetition()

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
		domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})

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

func (ps *PetitionCorrectionScheduleSubscriber) OnWaitBossApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnWaitBossApprovedCorrection"

	petition := event.CorrectionSchedule.TakePetition()

	scheduleShifts := petition.ScheduleShifts
	if len(scheduleShifts) == 0 {
		return nil
	}
	shift := scheduleShifts[0]
	project := shift.Project

	url := event.CorrectionSchedule.GetUrl(ps.clientDomain)

	subject := fmt.Sprintf("%d_%s_%s",
		petition.ID,
		project.Title,
		petition.Type.Title)
	message := fmt.Sprintf("Требуется согласование: %d_%s_%s_%s \n%s \n\nС уважением, \nВаш NXT WFM",
		petition.ID,
		project.Title,
		petition.Type.Title,
		event.CorrectionSchedule.Operator.Fio,
		url,
	)

	for _, rgID := range petition.GetRgIDList() {
		if rgID == event.EmployeeID {
			continue
		}
		notify := domain.NewNotificationWithParams(
			rgID,
			domain.TypePetitionBossApproveWaited,
			domain.ParamsNotification{Url: url})
		notify, err := ps.notifyRepo.Create(ctx, notify)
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
			_ = ps.mailSender.SendMail(message, subject, recipientEmp.Email)
		}
	}

	notify := domain.NewNotificationWithParams(
		petition.AuthorID,
		domain.TypePetitionBossApproveWaitedToAuthor,
		domain.ParamsNotification{Url: url})
	notify, err := ps.notifyRepo.Create(ctx, notify)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
	}

	// Отправить уведомление на клиент
	_ = ps.sendWsNotification(petition.AuthorID, notify)

	return nil
}

func (ps *PetitionCorrectionScheduleSubscriber) OnBossApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnBossApprovedCorrection"

	petition := event.CorrectionSchedule.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient,
		domain.TypePetitionBossApproved,
		domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) OnBossDeclinedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnBossDeclinedCorrection"

	petition := event.CorrectionSchedule.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient,
		domain.TypePetitionBossDeclined,
		domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) OnApprovedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnApprovedCorrection"

	recipientIDs := []int{event.CorrectionSchedule.OperatorID}

	for ix := range recipientIDs {
		notify := domain.NewNotificationWithParams(
			recipientIDs[ix],
			domain.TypePetitionApproved,
			domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) OnWatcherAddedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnWatcherAddedCorrection"

	recipientIDs := []int{event.CorrectionSchedule.OperatorID}

	for ix := range recipientIDs {
		notify := domain.NewNotificationWithParams(
			recipientIDs[ix],
			domain.TypePetitionWatcherAdded,
			domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

	petition := event.CorrectionSchedule.TakePetition()

	url := event.CorrectionSchedule.GetUrl(ps.clientDomain)

	performer, err := ps.employeeRepo.Get(ctx, event.EmployeeID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	subject := fmt.Sprintf("%d_%s", petition.ID, petition.Type.Title)
	message := fmt.Sprintf("%s добавил Вас наблюдателем в заявку: %d \n%s \n\nС уважением,\nВаш NXT WFM",
		performer.Fio,
		petition.ID,
		url,
	)

	for _, recipient := range event.RecipientList {
		if recipient == event.EmployeeID {
			continue
		}

		notify := domain.NewNotificationWithParams(
			recipient,
			domain.TypePetitionWatcherAdded,
			domain.ParamsNotification{Url: url})
		notify, err := ps.notifyRepo.Create(ctx, notify)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "notifyRepo.Create", err)
		}

		// Отправить уведомление на клиент
		_ = ps.sendWsNotification(recipient, notify)

		// Отправить письмо
		recipientEmp, err := ps.employeeRepo.Get(ctx, recipient)
		if err == nil && recipientEmp.Email != "" {
			_ = ps.mailSender.SendMail(message, subject, recipientEmp.Email)
		}

	}

	return nil
}

func (ps *PetitionCorrectionScheduleSubscriber) OnCommentCreatedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnCommentCreatedCorrection"

	recipients := []int{event.CorrectionSchedule.Petition.Author.ID, event.CorrectionSchedule.Operator.ID}
	if event.CorrectionSchedule.Petition.Performer != nil {
		recipients = append(recipients, event.CorrectionSchedule.Petition.Performer.ID)
	}

	for _, recipient := range recipients {
		if recipient == event.EmployeeID {
			continue
		}

		notify := domain.NewNotificationWithParams(
			recipient,
			domain.TypePetitionCommentAdded,
			domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) OnPerformerAssignedCorrection(ctx context.Context, event petition_event.PetitionCorrectionScheduleEvent) error {

	const fnName = "OnPerformerAssignedCorrection"

	petition := event.CorrectionSchedule.TakePetition()

	if (petition.PerformerID == 0) || (petition.PerformerID == event.EmployeeID) {
		return nil
	}

	recipient := petition.PerformerID
	notify := domain.NewNotificationWithParams(
		recipient, domain.TypePetitionPerformerAssigned,
		domain.ParamsNotification{Url: event.CorrectionSchedule.GetUrl(ps.clientDomain)})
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

func (ps *PetitionCorrectionScheduleSubscriber) sendWsNotification(recipient int, notify domain.Notification) error {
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
