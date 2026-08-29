package exchange_shift_subscriber

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	domain "github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/event"
	exchange_shift_subscriber_mocks "github.com/winterkl/shift-compliance-engine/internal/domain/petition/subscriber/exchange_shift/mocks"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"go.uber.org/mock/gomock"
)

type testSubscriber struct {
	*PetitionExchangeShiftSubscriber
	ctrl             *gomock.Controller
	notifyRepoMock   *exchange_shift_subscriber_mocks.MockiNotificationRepository
	notifierMock     *domain.MockNotifier
	mailSenderMock   *domain.MockMailSender
	employeeRepoMock *exchange_shift_subscriber_mocks.MockiEmployeeRepo
	petitionRepoMock *exchange_shift_subscriber_mocks.MockiPetitionRepo
}

func newTestSubscriber(t *testing.T) *testSubscriber {
	ctrl := gomock.NewController(t)
	notifyRepoMock := exchange_shift_subscriber_mocks.NewMockiNotificationRepository(ctrl)
	notifierMock := domain.NewMockNotifier(ctrl)
	mailSenderMock := domain.NewMockMailSender(ctrl)
	employeeRepoMock := exchange_shift_subscriber_mocks.NewMockiEmployeeRepo(ctrl)
	petitionRepoMock := exchange_shift_subscriber_mocks.NewMockiPetitionRepo(ctrl)

	sub := New(
		notifyRepoMock,
		notifierMock,
		mailSenderMock,
		employeeRepoMock,
		petitionRepoMock,
		"https://wfm.example.com",
	)

	return &testSubscriber{
		PetitionExchangeShiftSubscriber: sub,
		ctrl:                            ctrl,
		notifyRepoMock:                  notifyRepoMock,
		notifierMock:                    notifierMock,
		mailSenderMock:                  mailSenderMock,
		employeeRepoMock:                employeeRepoMock,
		petitionRepoMock:                petitionRepoMock,
	}
}

func TestSubscriber_OnCanceledExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID: 1,
		Petition:   &petition_entity.Petition{AuthorID: 10},
	}
	evt := petition_event.PetitionExchangeShiftEvent{ExchangeShift: exchange}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	err := tc.OnCanceledExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnDeclinedExchange(t *testing.T) {
	ctx := context.Background()

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID: 1,
		Operator:   &employee_entity.Employee{ID: 10},
	}
	evt := petition_event.PetitionExchangeShiftEvent{ExchangeShift: exchange}

	t.Run("Error_NotifyRepoFails", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{}, errors.New("db error"))

		err := tc.OnDeclinedExchange(ctx, evt)
		assert.Error(t, err)
	})

	t.Run("Error_WsFails", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(errors.New("ws error"))

		err := tc.OnDeclinedExchange(ctx, evt)
		assert.Error(t, err)
	})

	t.Run("Success", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		err := tc.OnDeclinedExchange(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnApprovedExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	acceptedShift := &schedule_entity.ScheduleShift{EmployeeID: 20}
	participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
		StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
		ScheduleShift: acceptedShift,
	}

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID:           1,
		OperatorID:           10,
		ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
	}
	evt := petition_event.PetitionExchangeShiftEvent{ExchangeShift: exchange}

	// Уведомление оператору 10 и принятому участнику 20
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(20), gomock.Any()).Return(nil)

	err := tc.OnApprovedExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnCommentCreatedExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	petition := &petition_entity.Petition{
		ID:        1,
		Author:    &employee_entity.Employee{ID: 10},
		Performer: &employee_entity.Employee{ID: 30},
	}

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID: 1,
		Operator:   &employee_entity.Employee{ID: 20},
		Petition:   petition,
	}

	// Автор комментария — оператор (20). Уведомления получат автор (10) и планировщик (30)
	evt := petition_event.PetitionExchangeShiftEvent{
		ExchangeShift: exchange,
		EmployeeID:    20,
	}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(30), gomock.Any()).Return(nil)

	err := tc.OnCommentCreatedExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnParticipateExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID: 1,
		Petition:   &petition_entity.Petition{AuthorID: 10},
	}
	evt := petition_event.PetitionExchangeShiftEvent{ExchangeShift: exchange}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

	err := tc.OnParticipateExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnParticipateRefuseExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{PetitionID: 1}
	evt := petition_event.PetitionExchangeShiftEvent{
		ExchangeShift: exchange,
		EmployeeID:    20, // Отклоненный участник
	}

	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(20), gomock.Any()).Return(nil)

	err := tc.OnParticipateRefuseExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_OnParticipateWaitBossApprovedExchange(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_NilOperatorShift_ReturnsEarly", func(t *testing.T) {
		tc := newTestSubscriber(t)
		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{ExchangeParticipants: nil}
		evt := petition_event.PetitionExchangeShiftEvent{ExchangeShift: exchange}
		assert.NoError(t, tc.OnParticipateWaitBossApprovedExchange(ctx, evt))
	})

	t.Run("Success_FullFlow_DifferentProjectsAndLocations", func(t *testing.T) {
		tc := newTestSubscriber(t)

		date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)

		authorShift := &schedule_entity.ScheduleShift{
			EmployeeID: 10,
			ProjectID:  1,
			Project:    &project_entity.Project{ID: 1, Title: "Проект А"},
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		operatorEmp := &employee_entity.Employee{
			ID:         20,
			Fio:        "Оператор О.О.",
			LocationID: 200,
			Location:   employee_entity.EmployeeLocation{Title: "Тверь"},
		}

		operatorShift := &schedule_entity.ScheduleShift{
			EmployeeID: 20,
			Employee:   operatorEmp,
			ProjectID:  2, // Разные проекты!
			Project:    &project_entity.Project{ID: 2, Title: "Проект Б"},
			Days:       []*schedule_entity.ScheduleShiftDay{{Day: date}},
		}

		participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
			ScheduleShift: operatorShift,
		}

		rgRole := project_entity.ProjectEmployeeRole{
			Role:       employee_entity.RoleRg,
			EmployeeID: 50,
		}
		authorShift.Project.EmployeeRoles = []project_entity.ProjectEmployeeRole{rgRole}

		petition := &petition_entity.Petition{
			ID:             1,
			AuthorID:       10,
			Type:           &petition_entity.PetitionType{Title: "Обмен сменами"},
			ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
			Author: &employee_entity.Employee{
				ID:         10,
				Fio:        "Автор А.А.",
				LocationID: 100, // Разные площадки!
				Location:   employee_entity.EmployeeLocation{Title: "Москва"},
			},
		}

		exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           1,
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
			Petition:             petition,
		}

		evt := petition_event.PetitionExchangeShiftEvent{
			ExchangeShift: exchange,
			RecipientList: []int{99}, // Другой откликнувшийся
		}

		// 1. Уведомления принятому оператору 20 (2 уведомления: отклик принят и отправлено на согласование)
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil).Times(2)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(20), gomock.Any()).Return(nil).Times(2)

		// 2. Уведомление отклоненному участнику 99
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(99), gomock.Any()).Return(nil)

		// 3. Уведомление автору 10
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 3}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(10), gomock.Any()).Return(nil)

		// 4. Уведомление и письмо руководителю RG (50)
		tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 4}, nil)
		tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(50), gomock.Any()).Return(nil)

		rgEmp := employee_entity.Employee{ID: 50, Email: "rg@example.com"}
		tc.employeeRepoMock.EXPECT().Get(ctx, 50).Return(rgEmp, nil)
		tc.mailSenderMock.EXPECT().SendMail(gomock.Any(), gomock.Any(), "rg@example.com").Return(nil)

		err := tc.OnParticipateWaitBossApprovedExchange(ctx, evt)
		assert.NoError(t, err)
	})
}

func TestSubscriber_OnParticipateApprovedExchange(t *testing.T) {
	ctx := context.Background()
	tc := newTestSubscriber(t)

	operatorShift := &schedule_entity.ScheduleShift{EmployeeID: 20}
	participant := &petition_exchange_shift_entity.PetitionExchangeParticipants{
		StatusID:      petition_exchange_shift_entity.AcceptedExchangeStatus,
		ScheduleShift: operatorShift,
	}

	exchange := &petition_exchange_shift_entity.PetitionExchangeShift{
		PetitionID:           1,
		ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{participant},
	}
	evt := petition_event.PetitionExchangeShiftEvent{
		ExchangeShift: exchange,
		RecipientList: []int{99},
	}

	// 1. Уведомление принятому оператору (20)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 1}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(20), gomock.Any()).Return(nil)

	// 2. Уведомление отклоненному участнику (99)
	tc.notifyRepoMock.EXPECT().Create(ctx, gomock.Any()).Return(domain.Notification{ID: 2}, nil)
	tc.notifierMock.EXPECT().SendMessageJSON(strconv.Itoa(99), gomock.Any()).Return(nil)

	err := tc.OnParticipateApprovedExchange(ctx, evt)
	assert.NoError(t, err)
}

func TestSubscriber_CancelExchangePetitionEvent(t *testing.T) {
	ctx := context.Background()
	employeeID := 10
	targetDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	days := []time.Time{targetDate}

	t.Run("Error_EmployeeRepoFails", func(t *testing.T) {
		tc := newTestSubscriber(t)

		tc.employeeRepoMock.EXPECT().
			Get(ctx, employeeID).
			Return(employee_entity.Employee{}, errors.New("emp error"))

		err := tc.CancelExchangePetitionEvent(ctx, employeeID, days)
		assert.Error(t, err)
	})

	t.Run("Success_CancelsAuthorAndParticipantPetitions", func(t *testing.T) {
		tc := newTestSubscriber(t)

		systemEmp := employee_entity.Employee{
			ID:     999,
			Login:  "system_robot",
			RoleID: employee_entity.RoleAdmin,
			Fio:    "Робот",
		}
		tc.employeeRepoMock.EXPECT().Get(ctx, employeeID).Return(systemEmp, nil)

		// 1. Заявка, где сотрудник — автор (совпадает дата)
		authorDay := &schedule_entity.ScheduleShiftDay{Day: targetDate}
		authorShift := &schedule_entity.ScheduleShift{Days: []*schedule_entity.ScheduleShiftDay{authorDay}}
		petitionAuthor := &petition_entity.Petition{
			ID:             1,
			ScheduleShifts: []*schedule_entity.ScheduleShift{authorShift},
		}
		exchangeAuthor := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID: 1,
			Petition:   petitionAuthor,
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShiftList(ctx, gomock.Any(), nil).
			Return([]*petition_exchange_shift_entity.PetitionExchangeShift{exchangeAuthor}, nil)

		// 2. Заявка, где сотрудник — участник с AcceptedExchangeStatus и WaitExchangeStatus
		partAccepted := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       101,
			StatusID: petition_exchange_shift_entity.AcceptedExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{
				EmployeeID: employeeID,
				Days:       []*schedule_entity.ScheduleShiftDay{{Day: targetDate}},
			},
		}

		partWaiting := &petition_exchange_shift_entity.PetitionExchangeParticipants{
			ID:       102,
			StatusID: petition_exchange_shift_entity.WaitExchangeStatus,
			ScheduleShift: &schedule_entity.ScheduleShift{
				EmployeeID: employeeID,
				Days:       []*schedule_entity.ScheduleShiftDay{{Day: targetDate}},
			},
		}

		exchangeParticipant := &petition_exchange_shift_entity.PetitionExchangeShift{
			PetitionID:           2,
			Petition:             &petition_entity.Petition{ID: 2},
			ExchangeParticipants: []*petition_exchange_shift_entity.PetitionExchangeParticipants{partAccepted, partWaiting},
		}

		tc.petitionRepoMock.EXPECT().
			GetExchangeShiftList(ctx, gomock.Any(), nil).
			Return([]*petition_exchange_shift_entity.PetitionExchangeShift{exchangeParticipant}, nil)

		// 3. Сохранение изменений в БД
		tc.petitionRepoMock.EXPECT().
			UpdateParticipants(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, parts []*petition_exchange_shift_entity.PetitionExchangeParticipants) error {
				assert.Len(t, parts, 2)
				assert.Equal(t, petition_exchange_shift_entity.CancelExchangeStatus, parts[0].StatusID)
				assert.Equal(t, petition_exchange_shift_entity.CancelExchangeStatus, parts[1].StatusID)
				return nil
			})

		tc.petitionRepoMock.EXPECT().
			BulkUpdatePetition(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, pets []*petition_entity.Petition) error {
				assert.NotEmpty(t, pets)
				return nil
			})

		err := tc.CancelExchangePetitionEvent(ctx, employeeID, days)
		assert.NoError(t, err)
	})
}
