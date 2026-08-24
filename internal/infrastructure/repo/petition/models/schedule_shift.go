package petition_repo_models

import (
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
)

type PetitionScheduleShift struct {
	ID              int `bun:"id,pk,autoincrement"`
	PetitionID      int
	Petition        *petition_entity.Petition `bun:"rel:belongs-to,join:petition_id=id"`
	ScheduleShiftID int
	ScheduleShift   *schedule_entity.ScheduleShift `bun:"rel:belongs-to,join:schedule_shift_id=id"`
}

func NewPetitionScheduleShiftList(petition *petition_entity.Petition) []*PetitionScheduleShift {
	ssList := make([]*PetitionScheduleShift, len(petition.ScheduleShifts))

	for ix := range petition.ScheduleShifts {
		ssList[ix] = &PetitionScheduleShift{
			PetitionID:      petition.ID,
			ScheduleShiftID: petition.ScheduleShifts[ix].ID,
		}
	}

	return ssList
}
