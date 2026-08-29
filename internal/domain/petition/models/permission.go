package petition_models

// TransitionID :: Идентификатор перехода
type TransitionID = int

const (
	// InProgress :: Взять в работу
	InProgress TransitionID = 1

	// Approve :: Согласовать
	Approve TransitionID = 2

	// Decline :: Отклонить
	Decline TransitionID = 3

	// Cancel :: Отменить
	Cancel TransitionID = 4

	// WaitBossApprove :: Отдать на согласование руководителю
	WaitBossApprove TransitionID = 5

	// BossApprove :: Согласовать со стороны руководителя
	BossApprove TransitionID = 6

	// BossDecline :: Отклонить со стороны руководителя
	BossDecline TransitionID = 7

	// WaitFeedback :: Запросить информацию
	WaitFeedback TransitionID = 8

	// ProvideFeedback :: Предоставить информацию
	ProvideFeedback TransitionID = 9

	// Delay :: Отложить
	Delay TransitionID = 10

	// SchedulerDecline :: Отклонение отправки на согласование
	SchedulerDecline TransitionID = 11

	// ReturnInProgress :: Вернуть в работу
	ReturnInProgress TransitionID = 12
)

var TransitionIDList = []TransitionID{
	InProgress,
	Approve,
	Decline,
	Cancel,
	WaitBossApprove,
	BossApprove,
	BossDecline,
	WaitFeedback,
	ProvideFeedback,
	Delay,
	SchedulerDecline,
	ReturnInProgress,
}

var MpTransitionTitle = map[TransitionID]string{
	InProgress:       "Взять в работу",
	Approve:          "Согласовать",
	Decline:          "Отклонить",
	Cancel:           "Отменить",
	WaitBossApprove:  "Отдать на согласование руководителю",
	BossApprove:      "Согласовать со стороны руководителя",
	BossDecline:      "Отклонить со стороны руководителя",
	WaitFeedback:     "Запросить информацию",
	ProvideFeedback:  "Предоставить информацию",
	Delay:            "Отложить",
	SchedulerDecline: "Отклонение отправки на согласование",
	ReturnInProgress: "Вернуть в работу",
}

// ActionID :: Идентификатор действий
type ActionID = int

const (
	// EditPerformer :: Назначить планировщика
	EditPerformer ActionID = 1

	// AddComment :: Добавить комментарий
	AddComment ActionID = 2

	// AddWatcher :: Добавить наблюдателя
	AddWatcher ActionID = 3

	// EditShift :: Изменить смену в заявках:
	// Изменение графика и Подработка
	EditShift ActionID = 4

	// Participate :: Оставить отклик к заявке на обмен сменами
	Participate ActionID = 5

	// ScheduleWork :: Работа с расписанием
	ScheduleWork ActionID = 6

	// EmployeeEditor :: Редактор пользователей
	EmployeeEditor ActionID = 7
)

var ActionIDList = []ActionID{
	EditPerformer,
	AddComment,
	AddWatcher,
	EditShift,
	Participate,
	ScheduleWork,
	EmployeeEditor,
}
