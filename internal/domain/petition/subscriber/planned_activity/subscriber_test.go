package planned_activity_subscriber

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	planned_activity_subscriber_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/planned_activity/mocks"
	"go.uber.org/mock/gomock"
)

type testSubscriber struct {
	*PetitionPlannedSubscriber
	ctrl             *gomock.Controller
	notifyRepoMock   *planned_activity_subscriber_mocks.MockiNotificationRepository
	notifierMock     *domain.MockNotifier
	mailSenderMock   *domain.MockMailSender
	employeeRepoMock *planned_activity_subscriber_mocks.MockiEmployeeRepo
}

func newTestSubscriber(t *testing.T) *testSubscriber {
	ctrl := gomock.NewController(t)
	notifyRepoMock := planned_activity_subscriber_mocks.NewMockiNotificationRepository(ctrl)
	notifierMock := domain.NewMockNotifier(ctrl)
	mailSenderMock := domain.NewMockMailSender(ctrl)
	employeeRepoMock := planned_activity_subscriber_mocks.NewMockiEmployeeRepo(ctrl)

	sub := New(
		notifyRepoMock,
		notifierMock,
		mailSenderMock,
		employeeRepoMock,
		"https://wfm.example.com",
	)

	return &testSubscriber{
		PetitionPlannedSubscriber: sub,
		ctrl:                      ctrl,
		notifyRepoMock:            notifyRepoMock,
		notifierMock:              notifierMock,
		mailSenderMock:            mailSenderMock,
		employeeRepoMock:          employeeRepoMock,
	}
}

func TestSubscriber_OnWaitFeedbackPlanned(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_AuthorMatchesRoleSv_SendsNotification", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				Author: &employee_entity.Employee{ID: employee_entity.RoleSv},
			},
		}
		evt := petition_event.PetitionPlannedEvent{Planned: pa}

		tc.notifyRepoMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(domain.Notification{ID: 10}, nil)

		tc.notifierMock.EXPECT().
			SendMessageJSON(strconv.Itoa(employee_entity.RoleSv), gomock.Any()).
			Return(nil)

		err := tc.OnWaitFeedbackPlanned(ctx, evt)
		assert.NoError(t, err)
	})

	t.Run("Success_AuthorNotRoleSv_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				Author: &employee_entity.Employee{ID: 99}, // Не RoleSv
			},
		}
		evt := petition_event.PetitionPlannedEvent{Planned: pa}

		err := tc.OnWaitFeedbackPlanned(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnProvideFeedbackPlanned(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_NoPerformerOrSelf_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)

		// 1. Исполнитель отсутствует (0)
		paNoPerformer := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{PerformerID: 0},
		}
		assert.NoError(t, tc.OnProvideFeedbackPlanned(ctx, petition_event.PetitionPlannedEvent{Planned: paNoPerformer}))

		// 2. Исполнитель совпадает с автором действия
		paSelf := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{PerformerID: 10},
		}
		assert.NoError(t, tc.OnProvideFeedbackPlanned(ctx, petition_event.PetitionPlannedEvent{Planned: paSelf, EmployeeID: 10}))
	})

	t.Run("Success_NotifiesPerformer", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{PerformerID: 30},
		}
		evt := petition_event.PetitionPlannedEvent{
			Planned:    pa,
			EmployeeID: 10,
		}

		tc.notifyRepoMock.EXPECT().
			Create(ctx, gomock.Any()).
			Return(domain.Notification{ID: 10}, nil)

		tc.notifierMock.EXPECT().
			SendMessageJSON(strconv.Itoa(30), gomock.Any()).
			Return(nil)

		err := tc.OnProvideFeedbackPlanned(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnWaitBossApprovedPlanned(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	pa := &entity.PetitionPlannedActivity{
		PetitionID: 1,
		Petition: &petition_entity.Petition{
			ID:       1,
			AuthorID: 10,
			Type:     &petition_entity.PetitionType{Title: "Плановая активность"},
		},
	}

	evt := petition_event.PetitionPlannedEvent{
		Planned:       pa,
		EmployeeID:    10,            // Автор является актором (пропускается в цикле RG)
		RecipientList: []int{10, 50}, // 50 — руководитель RG
	}

	// 1. Уведомление автору (10)
	tc.notifyRepoMock.EXPECT().
		Create(ctx, gomock.Any()).
		Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().
		SendMessageJSON(strconv.Itoa(10), gomock.Any()).
		Return(nil)

	// 2. Уведомление и письмо руководителю RG (50)
	tc.notifyRepoMock.EXPECT().
		Create(ctx, gomock.Any()).
		Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().
		SendMessageJSON(strconv.Itoa(50), gomock.Any()).
		Return(nil)

	rgEmp := employee_entity.Employee{ID: 50, Fio: "Руководитель Р.Р.", Email: "rg@example.com"}
	tc.employeeRepoMock.EXPECT().Get(ctx, 50).Return(rgEmp, nil)
	tc.mailSenderMock.EXPECT().SendMail(gomock.Any(), gomock.Any(), "rg@example.com").Return(nil)

	err := tc.OnWaitBossApprovedPlanned(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnBossApproved_And_Declined(t *testing.T) {
	ctx := context.Background()

	pa := &entity.PetitionPlannedActivity{
		PetitionID: 1,
		Petition:   &petition_entity.Petition{PerformerID: 30},
	}
	evt := petition_event.PetitionPlannedEvent{
		Planned:    pa,
		EmployeeID: 10,
	}

	t.Run("OnBossApprovedPlanned", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnBossApprovedPlanned(ctx, evt)
		assert.NoError(t, err)
	})

	t.Run("OnBossDeclinedPlanned", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnBossDeclinedPlanned(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnWatcherAddedPlanned(t *testing.T) {
	ctx := context.Background()

	t.Run("Error_PerformerGetFails", func(t *testing.T) {
		tc := newTestSubscriber(t)
		evt := petition_event.PetitionPlannedEvent{EmployeeID: 10}

		tc.employeeRepoMock.EXPECT().
			Get(ctx, 10).
			Return(employee_entity.Employee{}, errors.New("not found"))

		err := tc.OnWatcherAddedPlanned(ctx, evt)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition: &petition_entity.Petition{
				ID:   1,
				Type: &petition_entity.PetitionType{Title: "Плановая активность"},
			},
		}

		evt := petition_event.PetitionPlannedEvent{
			Planned:       pa,
			EmployeeID:    10,            // Исполнитель (автор действия)
			RecipientList: []int{10, 60}, // 10 пропускается, 60 получает уведомление и email
		}

		performer := employee_entity.Employee{ID: 10, Fio: "Планировщик П.П."}
		tc.employeeRepoMock.EXPECT().Get(ctx, 10).Return(performer, nil)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(60), gomock.Any()).Return(nil)

		watcher := employee_entity.Employee{ID: 60, Email: "watcher@example.com"}
		tc.employeeRepoMock.EXPECT().Get(ctx, 60).Return(watcher, nil)
		tc.mailSenderMock.EXPECT().SendMail(gomock.Any(), gomock.Any(), "watcher@example.com").Return(nil)

		err := tc.OnWatcherAddedPlanned(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnPerformerAssignedPlanned(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_PerformerZeroOrSelf_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			Petition: &petition_entity.Petition{PerformerID: 0},
		}
		evt := petition_event.PetitionPlannedEvent{Planned: pa}
		assert.NoError(t, tc.OnPerformerAssignedPlanned(ctx, evt))
	})

	t.Run("Success_NotifiesPerformer", func(t *testing.T) {
		tc := newTestSubscriber(t)

		pa := &entity.PetitionPlannedActivity{
			PetitionID: 1,
			Petition:   &petition_entity.Petition{PerformerID: 30},
		}
		evt := petition_event.PetitionPlannedEvent{
			Planned:    pa,
			EmployeeID: 10,
		}

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

		err := tc.OnPerformerAssignedPlanned(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_WsNotificationError(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	pa := &entity.PetitionPlannedActivity{
		PetitionID: 1,
		Petition:   &petition_entity.Petition{PerformerID: 30},
	}
	evt := petition_event.PetitionPlannedEvent{
		Planned:    pa,
		EmployeeID: 10,
	}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)

	// Ошибка вебсокета
	tc.notifierMock.EXPECT().
		SendMessageJSON(strconv.Itoa(30), gomock.Any()).
		Return(errors.New("ws error"))

	err := tc.OnPerformerAssignedPlanned(ctx, evt)
	assert.Error(t, err)
}
