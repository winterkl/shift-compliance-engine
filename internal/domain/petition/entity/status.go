package petition_entity

import (
	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
)

// StatusID :: Идентификатор статуса заявки
type StatusID = int

const (
	// StatusCreated :: Ждет поддержки (промежуточный статус)
	StatusCreated StatusID = 1

	// StatusInProgress :: В работе (промежуточный статус)
	StatusInProgress StatusID = 2

	// StatusApproved :: Согласовано (финальный статус)
	StatusApproved StatusID = 3

	// StatusDeclined :: Отклонено (финальный статус)
	StatusDeclined StatusID = 4

	// StatusCanceled :: Отменено (финальный статус)
	StatusCanceled StatusID = 5

	// StatusWaitingBossApprove :: Ждет согласования руководителя (промежуточный статус)
	StatusWaitingBossApprove StatusID = 6

	// StatusWaitingFeedback :: Ждет информации (промежуточный статус)
	StatusWaitingFeedback StatusID = 7

	// StatusProvidedFeedback :: Предоставить информацию (промежуточный статус)
	StatusProvidedFeedback StatusID = 8

	// StatusDelayed :: Отложено (промежуточный статус)
	StatusDelayed StatusID = 9

	// StatusWaitingExchange :: Ожидает обмена (промежуточный статус)
	StatusWaitingExchange StatusID = 10
)

var FinalStatusList = []StatusID{
	StatusApproved,
	StatusDeclined,
	StatusCanceled,
}

var MpStatusTitle = domain.MpIdentifierTitle{
	StatusCreated:            "Ждет поддержки",
	StatusInProgress:         "В работе",
	StatusApproved:           "Согласовано",
	StatusDeclined:           "Отклонено",
	StatusCanceled:           "Отменено",
	StatusWaitingBossApprove: "Ждет согласования",
	StatusWaitingFeedback:    "Ждет информации",
	StatusProvidedFeedback:   "Обновлено",
	StatusDelayed:            "Отложено",
	StatusWaitingExchange:    "Ожидает обмена",
}

type PetitionStatus struct {
	bun.BaseModel `bun:"table:petition_statuses"`
	ID            int `bun:"id,pk"`
	Alias         string
	Title         string
}

var CorrectionStatuses = []StatusID{
	StatusCreated,
	StatusInProgress,
	StatusApproved,
	StatusDeclined,
	StatusCanceled,
	StatusWaitingBossApprove,
	StatusWaitingFeedback,
	StatusProvidedFeedback,
	StatusDelayed,
}

var ExchangeStatuses = []StatusID{
	StatusCanceled,
	StatusDeclined,
	StatusApproved,
	StatusWaitingExchange,
	StatusWaitingBossApprove,
}

var PlannedStatuses = []StatusID{
	StatusCreated,
	StatusInProgress,
	StatusApproved,
	StatusDeclined,
	StatusCanceled,
	StatusWaitingBossApprove,
	StatusWaitingFeedback,
	StatusProvidedFeedback,
	StatusDelayed,
}

var IntermediateStatuses = []StatusID{
	StatusCreated,
	StatusInProgress,
	StatusWaitingBossApprove,
	StatusWaitingFeedback,
	StatusProvidedFeedback,
	StatusDelayed,
	StatusWaitingExchange,
}

var OverdueStatuses = []StatusID{StatusApproved, StatusDeclined, StatusCanceled}
