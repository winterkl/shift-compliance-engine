package petition_models

import petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"

const (
	CommentNotApproveBoss       = "Не согласовано РГ"
	CommentNoNeed               = "Нет потребности в такой смене в конкретный день/дни"
	CommentRadicalChange        = "Кардинальная смена/схем работы (должна согласовываться с РГ)"
	CommentNotSpecified         = "В заявке не указаны дата/время отработки + нет информации о согласования отпуска за свой счёт на этот период"
	CommentPresenceInOffice     = "В этот день/период запланированы активности, для которых обязательно присутствие в офисе"
	CommentNoResponse           = "Нет подходящего отклика"
	CommentExpiredChange        = "Истек срок актуальности заявки, обмен не состоялся"
	CommentNotRelevant          = "Не актуально"
	CommentSendingDecline       = "Отправка на согласование отклонена"
	CommentApprove              = "Согласовано"
	CommentBossDecline          = "Согласование отклонено"
	CommentEmployeeDismissal    = "Сотрудник уволен"
	CommentExpired              = "Истек срок актуальности заявки"
	CommentChangeDayAuthor      = "Заявка отменена. Оператору был изменен согласованный график"
	CommentChangeDayParticipate = "Отклик отменен. Оператору был изменен согласованный график"
	CommentTKViolation          = "Нарушение ТК"
	CommentWaitBossApprove      = "Согласование корректировки графика"
)

type commentPresetsByTransition map[TransitionID][]string
type commentPresetsByPetitionType map[int]commentPresetsByTransition

var commentPresets = commentPresetsByPetitionType{
	petition_entity.TypeChangeSchedule: {
		Decline: {
			CommentNotApproveBoss,
			CommentNoNeed,
			CommentRadicalChange,
			CommentNotSpecified,
			CommentPresenceInOffice,
			CommentTKViolation,
		},
		SchedulerDecline: {
			CommentSendingDecline,
		},
		WaitBossApprove: {
			CommentWaitBossApprove,
		},
		BossApprove: {
			CommentApprove,
		},
		BossDecline: {
			CommentBossDecline,
		},
	},
	petition_entity.TypeSideSchedule: {
		Decline: {
			CommentNotApproveBoss,
			CommentNoNeed,
			CommentRadicalChange,
			CommentNotSpecified,
			CommentPresenceInOffice,
			CommentTKViolation,
		},
		SchedulerDecline: {
			CommentSendingDecline,
		},
		WaitBossApprove: {
			CommentWaitBossApprove,
		},
		BossApprove: {
			CommentApprove,
		},
		BossDecline: {
			CommentBossDecline,
		},
	},
	petition_entity.TypeExchangeShift: {
		Decline: {
			CommentNotApproveBoss,
		},
		Cancel: {
			CommentNoResponse,
			CommentExpiredChange,
			CommentNotRelevant,
		},
	},
	petition_entity.TypePlannedActivity: {
		SchedulerDecline: {
			CommentSendingDecline,
		},
		BossDecline: {
			CommentBossDecline,
		},
	},
}

func GetCommentPresets(typeID int, transitionID TransitionID) []string {
	byTransition, ok := commentPresets[typeID]
	if !ok {
		return []string{}
	}

	comments, ok := byTransition[transitionID]
	if !ok {
		return []string{}
	}

	return comments
}
