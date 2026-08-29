package correction_schedule_subscriber

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	correction_schedule_subscriber_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/correction_schedule/mocks"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

type testSubscriber struct {
	*PetitionCorrectionScheduleSubscriber
	ctrl             *gomock.Controller
	notifyRepoMock   *correction_schedule_subscriber_mocks.MockiNotificationRepository
	notifierMock     *domain.MockNotifier
	mailSenderMock   *domain.MockMailSender
	employeeRepoMock *correction_schedule_subscriber_mocks.MockiEmployeeRepo
}

func newTestSubscriber(t *testing.T) *testSubscriber {
	ctrl := gomock.NewController(t)
	notifyRepoMock := correction_schedule_subscriber_mocks.NewMockiNotificationRepository(ctrl)
	notifierMock := domain.NewMockNotifier(ctrl)
	mailSenderMock := domain.NewMockMailSender(ctrl)
	employeeRepoMock := correction_schedule_subscriber_mocks.NewMockiEmployeeRepo(ctrl)

	sub := New(
		notifyRepoMock,
		notifierMock,
		mailSenderMock,
		employeeRepoMock,
		"https://wfm.example.com",
	)

	return &testSubscriber{
		PetitionCorrectionScheduleSubscriber: sub,
		ctrl:                                 ctrl,
		notifyRepoMock:                       notifyRepoMock,
		notifierMock:                         notifierMock,
		mailSenderMock:                       mailSenderMock,
		employeeRepoMock:                     employeeRepoMock,
	}
}

func TestSubscriber_OnDeclinedCorrection(t *testing.T) {
	ctx := context.Background()

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: 1,
		Operator:   &employee_entity.Employee{ID: 10},
	}
	evt := petition_event.PetitionCorrectionScheduleEvent{
		CorrectionSchedule: correction,
	}

	t.Run("Error_NotifyRepoFails", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(domain.Notification{}, errors.New("db error"))

		err := tc.OnDeclinedCorrection(ctx, evt)
		assert.Error(t, err)
	})

	t.Run("Error_WsNotificationFails", func(t *testing.T) {
		tc := newTestSubscriber(t)

		savedNotify := domain.Notification{ID: 100, EmployeeID: 10}
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(savedNotify, nil)

		tc.notifierMock.EXPECT().
			SendMessageJSON(strconv.Itoa(10), gomock.Any()).
			Return(errors.New("ws error"))

		err := tc.OnDeclinedCorrection(ctx, evt)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestSubscriber(t)

		savedNotify := domain.Notification{ID: 100, EmployeeID: 10}
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(savedNotify, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		err := tc.OnDeclinedCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnWaitFeedbackCorrection(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_NotifiesBothOperatorAndAuthor", func(t *testing.T) {
		tc := newTestSubscriber(t)

		// Оператор (10) отличается от автора (20) -> уйдут 2 уведомления
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			OperatorID: 10,
			Petition: &petition_entity.Petition{
				Author: &employee_entity.Employee{ID: 20},
			},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correction,
		}

		// 1. Уведомление оператору
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		// 2. Уведомление автору
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		err := tc.OnWaitFeedbackCorrection(ctx, evt)
		assert.NoError(t, err)
	})

	t.Run("Success_OperatorIsAuthor_NotifiesOnce", func(t *testing.T) {
		tc := newTestSubscriber(t)

		// Оператор (10) совпадает с автором (10) -> уведомление отправляется 1 раз
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			OperatorID: 10,
			Petition: &petition_entity.Petition{
				Author: &employee_entity.Employee{ID: 10},
			},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correction,
		}

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		err := tc.OnWaitFeedbackCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnProvideFeedbackCorrection(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_NoPerformerOrSelf_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)

		// Исполнитель отсутствует (0)
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{PerformerID: 0},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{CorrectionSchedule: correction}
		assert.NoError(t, tc.OnProvideFeedbackCorrection(ctx, evt))

		// Исполнитель совпадает с актором события
		correctionSelf := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{PerformerID: 10},
		}
		evtSelf := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correctionSelf,
			EmployeeID:         10,
		}
		assert.NoError(t, tc.OnProvideFeedbackCorrection(ctx, evtSelf))
	})

	t.Run("Success_NotifiesPerformer", func(t *testing.T) {
		tc := newTestSubscriber(t)

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{PerformerID: 30},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correction,
			EmployeeID:         10, // Другой пользователь предоставил фидбек
		}

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnProvideFeedbackCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnWaitBossApprovedCorrection(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_NoShifts_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)
		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{ScheduleShifts: nil},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{CorrectionSchedule: correction}
		assert.NoError(t, tc.OnWaitBossApprovedCorrection(ctx, evt))
	})

	t.Run("Success_FullFlowWithEmail", func(t *testing.T) {
		tc := newTestSubscriber(t)

		rgRole := project_entity.ProjectEmployeeRole{
			Role:     employee_entity.RoleRg,
			Employee: employee_entity.Employee{ID: 50},
		}

		shift := &schedule_entity.ScheduleShift{
			Type: schedule_entity.TYPE_PLANNED_SHAPSHOT,
			Project: &project_entity.Project{
				Title:         "Проект А",
				EmployeeRoles: []project_entity.ProjectEmployeeRole{rgRole},
			},
		}

		petition := &petition_entity.Petition{
			ID:             1,
			AuthorID:       10,
			Type:           &petition_entity.PetitionType{Title: "Изменение графика"},
			ScheduleShifts: []*schedule_entity.ScheduleShift{shift},
		}

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Operator:   &employee_entity.Employee{Fio: "Оператор О.О."},
			Petition:   petition,
		}

		evt := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correction,
			EmployeeID:         99, // Актор не является RG
		}

		// 1. Уведомление и письмо для руководителя RG (50)
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(50), gomock.Any()).Return(nil)

		rgEmp := employee_entity.Employee{ID: 50, Email: "rg@example.com"}
		tc.employeeRepoMock.EXPECT().Get(ctx, 50).Return(rgEmp, nil)
		tc.mailSenderMock.EXPECT().SendMail(gomock.Any(), gomock.Any(), "rg@example.com").Return(nil)

		// 2. Уведомление автору заявки (10)
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		err := tc.OnWaitBossApprovedCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnBossApproved_And_Declined(t *testing.T) {
	ctx := context.Background()

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: 1,
		Petition:   &petition_entity.Petition{PerformerID: 30},
	}
	evt := petition_event.PetitionCorrectionScheduleEvent{
		CorrectionSchedule: correction,
		EmployeeID:         10, // Руководитель согласовал/отклонил
	}

	t.Run("OnBossApprovedCorrection", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnBossApprovedCorrection(ctx, evt)
		assert.NoError(t, err)
	})

	t.Run("OnBossDeclinedCorrection", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnBossDeclinedCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnApprovedCorrection(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: 1,
		OperatorID: 10,
	}
	evt := petition_event.PetitionCorrectionScheduleEvent{CorrectionSchedule: correction}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	err := tc.OnApprovedCorrection(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnWatcherAddedCorrection(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	petition := &petition_entity.Petition{
		ID:   1,
		Type: &petition_entity.PetitionType{Title: "Изменение графика"},
	}

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: 1,
		OperatorID: 10,
		Petition:   petition,
	}

	evt := petition_event.PetitionCorrectionScheduleEvent{
		CorrectionSchedule: correction,
		EmployeeID:         42,            // Исполнитель, добавивший наблюдателя
		RecipientList:      []int{42, 60}, // 42 пропускается (сам автор), 60 получает
	}

	// 1. Уведомление оператору заявки (10)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	// 2. Данные исполнителя для формирования текста письма
	performer := employee_entity.Employee{ID: 42, Fio: "Планировщик П.П."}
	tc.employeeRepoMock.EXPECT().Get(ctx, 42).Return(performer, nil)

	// 3. Уведомление и письмо наблюдателю (60)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(60), gomock.Any()).Return(nil)

	watcher := employee_entity.Employee{ID: 60, Email: "watcher@example.com"}
	tc.employeeRepoMock.EXPECT().Get(ctx, 60).Return(watcher, nil)
	tc.mailSenderMock.EXPECT().SendMail(gomock.Any(), gomock.Any(), "watcher@example.com").Return(nil)

	err := tc.OnWatcherAddedCorrection(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnCommentCreatedCorrection(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	petition := &petition_entity.Petition{
		ID:        1,
		Author:    &employee_entity.Employee{ID: 10},
		Performer: &employee_entity.Employee{ID: 30},
	}

	correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
		PetitionID: 1,
		Operator:   &employee_entity.Employee{ID: 20},
		Petition:   petition,
	}

	// Автор комментария — исполнитель (30). Уведомление должны получить автор (10) и оператор (20)
	evt := petition_event.PetitionCorrectionScheduleEvent{
		CorrectionSchedule: correction,
		EmployeeID:         30,
	}

	// Уведомление автору (10)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	// Уведомление оператору (20)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(20), gomock.Any()).Return(nil)

	err := tc.OnCommentCreatedCorrection(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnPerformerAssignedCorrection(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_PerformerZeroOrSelf_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			Petition: &petition_entity.Petition{PerformerID: 0},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{CorrectionSchedule: correction}
		assert.NoError(t, tc.OnPerformerAssignedCorrection(ctx, evt))
	})

	t.Run("Success_NotifiesPerformer", func(t *testing.T) {
		tc := newTestSubscriber(t)

		correction := &petition_correction_schedule_entity.PetitionCorrectionSchedule{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{PerformerID: 30},
		}
		evt := petition_event.PetitionCorrectionScheduleEvent{
			CorrectionSchedule: correction,
			EmployeeID:         10, // Назначил другой сотрудник
		}

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnPerformerAssignedCorrection(ctx, evt)
		assert.NoError(t, err)
	})
}
