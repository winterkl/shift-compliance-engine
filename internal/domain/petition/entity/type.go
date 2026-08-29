package petition_entity

import (
	"github.com/uptrace/bun"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
)

type TypeID = int

const (
	// TypeChangeSchedule Изменение текущего графика
	TypeChangeSchedule TypeID = 1
	// TypeSideSchedule Подработка
	TypeSideSchedule TypeID = 2
	// TypeExchangeShift Обмен сменами
	TypeExchangeShift TypeID = 3
	// TypePlannedActivity Запланированная деятельность
	TypePlannedActivity TypeID = 4
)

var MpPetitionType = map[TypeID]string{
	TypeChangeSchedule:  "Изменение текущего графика",
	TypeSideSchedule:    "Подработка",
	TypeExchangeShift:   "Обмен сменами",
	TypePlannedActivity: "Запланированная деятельность",
}

type PetitionType struct {
	bun.BaseModel `bun:"table:petition_types"`
	ID            int `bun:"id,pk"`
	Alias         string
	Title         string
}

var MpCorrectionType = domain.MpIdentifierTitle{
	TypeChangeSchedule: "Изменение текущего графика",
	TypeSideSchedule:   "Подработка",
}
