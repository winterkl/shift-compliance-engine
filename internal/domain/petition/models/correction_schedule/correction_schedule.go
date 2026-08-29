package petition_correction_schedule_models

import "time"

type CorrectionScheduleFilter struct {
	StatusIDList        []int
	ExcludeStatusIDList []int
	TypeIDList          []int
	ProjectIDList       []int
	ProjectGroupIDList  []int
	OperatorIDList      []int
	ScheduleBeginAt     time.Time
	ScheduleEndAt       time.Time
}
