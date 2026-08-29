package petition_correction_schedule_usecase

import (
	"context"
	"log/slog"
	"slices"
	"sort"
	"time"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_correction_schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/correction_schedule"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_models "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models"
	petition_change_schedule_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/correction_schedule/dto"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	"github.com/winterkl/shift-compliance-engine/internal/domain/schedule/models"
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"

	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

const pkgName = "petition_correction_schedule_usecase"

type UseCase struct {
	// Репозитории
	petitionRepo iPetitionRepo
	shiftDayRepo iShiftDayRepo
	shiftRepo    iShiftRepo
	employeeRepo iEmployeeRepo

	// Юзкейсы
	petitionUC iPetitionUC

	// Вспомогательные сервисы и переменные
	trm               domain.TransactionManager
	audit             domain.Audit
	dispatcher        domain.Dispatcher
	tkTemplateService iTKTemplateService
	logger            domain.Logger
	clientDomain      string
}

func New(
	// Репозитории
	petitionRepo iPetitionRepo,
	shiftRepo iShiftRepo,
	shiftDayRepo iShiftDayRepo,
	employeeRepo iEmployeeRepo,

	// Юзкейсы
	petitionUC iPetitionUC,
	trm domain.TransactionManager,
	audit domain.Audit,
	dispatcher domain.Dispatcher,
	tkTemplateService iTKTemplateService,
	logger domain.Logger,
	clientDomain string,
) *UseCase {
	return &UseCase{
		petitionRepo:      petitionRepo,
		shiftRepo:         shiftRepo,
		shiftDayRepo:      shiftDayRepo,
		employeeRepo:      employeeRepo,
		petitionUC:        petitionUC,
		trm:               trm,
		audit:             audit,
		dispatcher:        dispatcher,
		tkTemplateService: tkTemplateService,
		logger:            logger,
		clientDomain:      clientDomain,
	}
}

// GetInfo Новая заявка - Изменение графика / Подработка
func (uc *UseCase) GetInfo(ctx context.Context, reqData *petition_change_schedule_dto.GetInfoCorrectScheduleRequest) (
	[]*petition_change_schedule_dto.GetInfoCorrectScheduleResponse, error) {

	const fnName = "GetInfo"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	// Дни со сменами
	days, err := uc.shiftDayRepo.FindByOperatorDates(ctx, reqData.EmployeeID, schedule_entity.TYPE_REAL, reqData.Dates)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}

	beginAt, endAt := period.GetMinMaxDate(reqData.Dates)
	mapExistPetitions, err := uc.existPetitionsUrl(ctx, beginAt, endAt, reqData.EmployeeID)
	if err != nil {
		return nil, err
	}

	return petition_change_schedule_dto.NewGetInfoCorrectScheduleResponseList(days, mapExistPetitions), nil
}

// CreateChangeSchedule Создание заявки на изменение графика
func (uc *UseCase) CreateChangeSchedule(ctx context.Context, reqData *petition_change_schedule_dto.CreateChangeScheduleRequest) error {

	const fnName = "CreateChangeSchedule"

	dates := petition_models.GetDates(reqData.Days)
	beginAt, endAt := period.GetMinMaxDate(dates)

	if err := uc.validTKViolation(ctx, reqData.EmployeeID, reqData.Days, reqData.User); err != nil {
		return err
	}

	// Проверка на запланированные отпуска
	if err := uc.validPlannedVacation(reqData.Days); err != nil {
		return err
	}

	// Дни со сменами
	days, err := uc.shiftDayRepo.FindByOperatorDates(ctx, reqData.EmployeeID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}
	// Если дней нет, то нечего изменять
	if len(days) == 0 {
		return &apperrors.ScheduleShiftDaysNotExist{Dates: dates}
	}

	// Создание графика с измененными сменами
	ssDays := petition_models.MapDays(reqData.Days)

	// Проверка граничных дней на пересечение
	if err = uc.validIntersect(ctx, days[0], ssDays); err != nil {
		return err
	}
	if err = uc.validIntersect(ctx, days[len(days)-1], ssDays); err != nil {
		return err
	}

	changedScheduleShift := schedule_entity.NewScheduleShiftChanged(
		beginAt,
		endAt,
		days[0].Shift.Employee,
		days[0].Shift.Project,
		ssDays,
	)

	err = changedScheduleShift.Valid()
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "changedScheduleShift.Valid", err)
	}

	// Создание слепка текущего графика
	snapshotScheduleShift := schedule_entity.NewScheduleShiftSnapshot(beginAt, endAt, days)

	petition := reqData.ToPetitionEntity()

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		err = uc.createPetition(ctx, petition, changedScheduleShift, snapshotScheduleShift)
		if err != nil {
			return err
		}

		err = uc.petitionRepo.CreateCorrectionSchedule(ctx, reqData.ToPetitionCorrectEntity(petition.ID))
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateCorrectionSchedule", err)
		}

		if reqData.Comment != "" {
			if err = uc.petitionRepo.CreateComment(ctx,
				petition_entity.NewPetitionComment(petition.ID, reqData.User.ID, reqData.Comment)); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
			}
		}

		return err
	})

	if err != nil {
		return err
	}

	err = uc.createAudit(ctx, petition.ID, reqData.User)
	if err != nil {
		return err
	}

	return nil
}

// CreateSideSchedule Создание заявки на подработку
func (uc *UseCase) CreateSideSchedule(ctx context.Context, reqData *petition_change_schedule_dto.CreateSideScheduleRequest) error {

	const fnName = "CreateSideSchedule"

	dates := petition_models.GetDates(reqData.Days)
	beginAt, endAt := period.GetMinMaxDate(dates)

	if err := uc.validTKViolation(ctx, reqData.EmployeeID, reqData.Days, reqData.User); err != nil {
		return err
	}

	// Проверка на запланированные отпуска
	if err := uc.validPlannedVacation(reqData.Days); err != nil {
		return err
	}

	// Дни со сменами
	days, err := uc.shiftDayRepo.FindByOperatorDates(ctx, reqData.EmployeeID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}
	// Если дней нет, то не к чему добавлять подработку
	if len(days) == 0 {
		return &apperrors.ScheduleShiftDaysNotExist{Dates: dates}
	}

	// Проверка пересечения смен подработки с графиками работы
	err = petition_models.IntersectWorkShifts(days, reqData.Days)
	if err != nil {
		return err
	}

	// Создание графика на подработку
	ssDays := petition_models.MapDays(reqData.Days)

	// Проверка граничных дней на пересечение
	if err = uc.validIntersect(ctx, days[0], ssDays); err != nil {
		return err
	}
	if err = uc.validIntersect(ctx, days[len(days)-1], ssDays); err != nil {
		return err
	}

	sideScheduleShift := schedule_entity.NewScheduleShiftSide(
		beginAt,
		endAt,
		days[0].Shift.Employee,
		days[0].Shift.Project,
		ssDays,
	)
	err = sideScheduleShift.Valid()
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "sideScheduleShift.Valid", err)
	}

	// Создание слепка текущего графика
	snapshotScheduleShift := schedule_entity.NewScheduleShiftSnapshot(beginAt, endAt, days)

	petition := reqData.ToPetitionEntity()

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		err = uc.createPetition(ctx, petition, sideScheduleShift, snapshotScheduleShift)
		if err != nil {
			return err
		}

		err = uc.petitionRepo.CreateCorrectionSchedule(ctx, reqData.ToPetitionCorrectEntity(petition.ID))
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateCorrectionSchedule", err)
		}

		if reqData.Comment != "" {
			if err = uc.petitionRepo.CreateComment(ctx,
				petition_entity.NewPetitionComment(petition.ID, reqData.User.ID, reqData.Comment)); err != nil {
				return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateComment", err)
			}
		}

		return err
	})

	if err != nil {
		return err
	}

	err = uc.createAudit(ctx, petition.ID, reqData.User)
	if err != nil {
		return err
	}

	return nil
}

func (uc *UseCase) validPlannedVacation(
	days []*petition_models.DayItem,
) error {
	const fnName = "validPlannedVacation"

	var errPlannedVacationPetitionCreate apperrors.PlannedVacationPetitionCreate
	for ix := range days {
		if days[ix].DayType == schedule_entity.VacationDayTypeID {
			errPlannedVacationPetitionCreate.AddField(time.Time(days[ix].Date))
		}
	}

	if errPlannedVacationPetitionCreate.HasError() {
		return &errPlannedVacationPetitionCreate
	}

	return nil
}

func (uc *UseCase) validIntersect(
	ctx context.Context,
	realDay *schedule_entity.ScheduleShiftDay,
	changedDays []*schedule_entity.ScheduleShiftDay,
) error {
	const fnName = "validIntersect"

	// Проверка на пересечение смен
	days, err := uc.shiftDayRepo.GetSiblings(ctx, *realDay)
	for key := range days {
		for _, changedDay := range changedDays {
			if days[key].Day.Equal(changedDay.Day) {
				days[key] = *changedDay
			}
		}
	}
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.GetSiblings", err)
	}
	if err = models.ValidIntersect(days); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "ValidIntersect", err)
	}

	return nil
}

func (uc *UseCase) validTKViolation(
	ctx context.Context,
	EmployeeID int,
	days []*petition_models.DayItem,
	user *domain.UserIdentity,
) error {

	const fnName = "validTKViolation"

	dates := petition_models.GetDates(days)
	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})

	first := dates[0].AddDate(0, 0, -1)
	last := dates[len(dates)-1].AddDate(0, 0, 1)

	extendDates := append([]time.Time{first}, dates...)
	extendDates = append(extendDates, last)

	// Дни со сменами
	shiftDays, err := uc.shiftDayRepo.FindByOperatorDates(ctx, EmployeeID, schedule_entity.TYPE_REAL, extendDates)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "uc.exchangeRepo.GetExchangeByPeriod", err)
	}
	// Если дней нет, то нечего проверять
	if len(shiftDays) == 0 {
		return nil
	}

	req := tk_template_service.NewCheckRequest(EmployeeID, shiftDays[0].Shift.ProjectID, true)

	// Добавляем все смены
	for _, ssDay := range shiftDays {
		if ssDay.DayTypeID == schedule_entity.DayTypeWorkID {
			for _, ws := range ssDay.WorkShifts {
				req.AddShift(ssDay.Day, ws.GetBeginAsDateTime(), ws.GetEndAsDateTime())
			}
		}
	}

	// Добавляем все целевые смены
	for _, ssDay := range petition_models.MapDays(days) {
		if ssDay.DayTypeID == schedule_entity.DayTypeWorkID {
			for _, ws := range ssDay.WorkShifts {
				req.AddTargetShift(ssDay.Day, ws.GetBeginAsDateTime(), ws.GetEndAsDateTime())
			}
		}
	}

	violations, err := uc.tkTemplateService.CheckPetition(ctx, req)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "tkTemplateService.CheckPetition", err)
	}

	var errTKViolationPetitionCreate apperrors.TKViolationPetitionCreate
	if user.RoleID == employee_entity.RoleOp {
		for ix := range violations {
			if violations[ix].IsCancel {
				errTKViolationPetitionCreate.AddField(violations[ix].GetTitle())
			}
		}
	}

	if errTKViolationPetitionCreate.HasError() {
		return &errTKViolationPetitionCreate
	}

	return nil
}

func (uc *UseCase) createPetition(
	ctx context.Context,
	petition *petition_entity.Petition,
	correctionSS, snapshotSS *schedule_entity.ScheduleShift,
) error {
	const fnName = "createPetition"

	var err error

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		correctionSS, err = uc.shiftRepo.StorePetitionV2(ctx, correctionSS)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.StorePetitionV2[correction]", err)
		}
		petition.ScheduleShifts = append(petition.ScheduleShifts, correctionSS)

		snapshotSS, err = uc.shiftRepo.StorePetitionV2(ctx, snapshotSS)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.StorePetitionV2[snapshot]", err)
		}
		petition.ScheduleShifts = append(petition.ScheduleShifts, snapshotSS)

		err = uc.petitionRepo.CreatePetition(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePetition", err)
		}

		err = uc.petitionRepo.CreatePetitionScheduleShift(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePetitionScheduleShift", err)
		}

		return err
	})
	if err != nil {
		return err
	}

	return nil
}

func (uc *UseCase) createAudit(ctx context.Context, petitionID int, user *domain.UserIdentity) error {

	const fnName = "createAudit"

	correctionPetition, err := uc.petitionRepo.GetCorrectionSchedule(ctx, petitionID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}
	event := petition_audit.NewCreateCorrectionScheduleAudit(correctionPetition, user.ID)
	if err = uc.audit.Create(ctx, event); err != nil {
		uc.logger.Warning("PetitionCorrectionScheduleUseCase - CreateCorrectionSchedule - audit.Create", slog.Any("err", err))
	}

	return nil
}

// existPetitionsUrl Проверка на существование ранее созданной заявки на изменение, подработку, обмен
func (uc *UseCase) existPetitionsUrl(ctx context.Context, beginAt, endAt time.Time, employeeID int) (map[time.Time]string, error) {

	const fnName = "existPetitionsUrl"

	correction, err := uc.petitionRepo.FindOpenedOrApproved(
		ctx,
		beginAt,
		endAt,
		[]int{petition_entity.TypeChangeSchedule, petition_entity.TypeSideSchedule},
		employeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.FindOpenedOrApproved", err)
	}
	exchangeShifts, err := uc.petitionRepo.GetExchangeByPeriod(
		ctx,
		beginAt,
		endAt,
		employeeID,
		petition_entity.IntermediateStatuses)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeByPeriod", err)
	}

	mapExistPetition := make(map[time.Time]string, len(correction)+len(exchangeShifts))

	for ix := range exchangeShifts {
		for _, ep := range exchangeShifts[ix].ExchangeParticipants {
			if ep.ScheduleShift.EmployeeID == employeeID {
				if !slices.Contains(petition_exchange_shift_entity.BadExchangeStatuses, ep.StatusID) {
					ssPeriod := time_utils.PeriodToSlice(ep.ScheduleShift.BeginAt, ep.ScheduleShift.EndAt)
					for jx := range ssPeriod {
						mapExistPetition[ssPeriod[jx]] = exchangeShifts[ix].GetUrl(uc.clientDomain)
					}
					continue
				}
			}
		}
	}

	for ix := range correction {
		shift := correction[ix].Petition.GetEditableShift()
		ssPeriod := time_utils.PeriodToSlice(shift.BeginAt, shift.EndAt)
		for jx := range ssPeriod {
			mapExistPetition[ssPeriod[jx]] = correction[ix].GetUrl(uc.clientDomain)
		}
	}

	return mapExistPetition, nil
}

func (uc *UseCase) GetCorrectionScheduleList(
	ctx context.Context,
	reqData *petition_change_schedule_dto.GetCorrectionScheduleListRequest,
	pagination *paginate.Pagination,
) ([]*petition_change_schedule_dto.GetCorrectionScheduleListResponse, error) {

	const fnName = "GetCorrectionScheduleList"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	// Приводим начало и конец интервалов, к началу и концу дня
	reqData.StartEndOfDay()

	// Устанавливаем обязательные поля для выгрузки
	reqData.SetRequiredFields()

	correctionList, err := uc.petitionRepo.GetCorrectionScheduleList(ctx, reqData, pagination)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionScheduleList", err)
	}

	return petition_change_schedule_dto.NewGetCorrectionScheduleListResponse(correctionList), nil
}

func (uc *UseCase) GetCorrectionSchedule(
	ctx context.Context,
	reqData *petition_change_schedule_dto.GetCorrectionScheduleRequest,
) (*petition_change_schedule_dto.GetCorrectionScheduleResponse, error) {

	const fnName = "GetCorrectionSchedule"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	correction, err := uc.petitionRepo.GetCorrectionSchedule(ctx, reqData.ID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetCorrectionSchedule", err)
	}

	// Доступен ли пользователю просмотр данной заявки
	if err = reqData.VerifyUserAccess(correction.OperatorID); err != nil {
		return nil, err
	}

	// Разрешенные действия с заявкой
	actions := uc.getPermission(correction, reqData.User)

	// Нужны часы за целый месяц, а не только в рамках заявки
	realDaysByMonth, err := uc.getRealDays(ctx, correction)
	if err != nil {
		return nil, err
	}

	violations, err := uc.getTKViolation(ctx, correction, realDaysByMonth)
	if err != nil {
		return nil, err
	}

	return petition_change_schedule_dto.NewGetCorrectionScheduleResponse(
		correction,
		actions,
		reqData.User,
		realDaysByMonth,
		violations), nil
}

func (uc *UseCase) getRealDays(
	ctx context.Context,
	correction *petition_correction_schedule_entity.PetitionCorrectionSchedule,
) (map[int][]*schedule_entity.ScheduleShiftDay, error) {

	const fnName = "getRealDays"

	realDaysByMonth := make(map[int][]*schedule_entity.ScheduleShiftDay)
	for _, ss := range correction.TakePetition().ScheduleShifts {
		if ss.IsChange() || ss.IsSide() || ss.IsPlannedSnapshot() {
			for _, day := range ss.Days {
				if _, ok := realDaysByMonth[int(day.Day.Month())]; !ok {
					// Получаем первый день месяца
					startOfMonth := time.Date(day.Day.Year(), day.Day.Month(), 1, 0, 0, 0, 0, time.UTC)
					// Получаем последний день месяца
					endOfMonth := startOfMonth.AddDate(0, 1, -1)

					realDays, err := uc.shiftDayRepo.FindRealShiftDays(
						ctx,
						startOfMonth,
						endOfMonth,
						nil,
						[]int{correction.OperatorID},
						nil,
						nil,
						false)
					if err != nil {
						return realDaysByMonth, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindRealShiftDays", err)
					}

					for key := range realDays {
						realDaysByMonth[int(day.Day.Month())] = append(realDaysByMonth[int(day.Day.Month())], &realDays[key])
					}
				}
			}
		}
	}

	return realDaysByMonth, nil
}

func (uc *UseCase) getTKViolation(
	ctx context.Context,
	correction *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	days map[int][]*schedule_entity.ScheduleShiftDay,
) ([]*tk_template_service.Violation, error) {

	const fnName = "getTKViolation"

	petition := correction.TakePetition()

	if len(petition.ScheduleShifts) <= 0 {
		return []*tk_template_service.Violation{}, nil
	}

	req := tk_template_service.NewCheckRequest(correction.OperatorID, petition.ScheduleShifts[0].ProjectID, true)

	// Добавляем все смены
	for _, ssDays := range days {
		for _, ssDay := range ssDays {
			if ssDay.DayTypeID == schedule_entity.DayTypeWorkID {
				for _, ws := range ssDay.WorkShifts {
					req.AddShift(ssDay.Day, ws.GetBeginAsDateTime(), ws.GetEndAsDateTime())
				}
			}
		}
	}

	// Добавляем все целевые смены
	for _, ss := range petition.ScheduleShifts {
		if ss.IsChange() || ss.IsSide() {
			for _, ssDay := range ss.Days {
				if ssDay.DayTypeID == schedule_entity.DayTypeWorkID {
					for _, ws := range ssDay.WorkShifts {
						req.AddTargetShift(ssDay.Day, ws.GetBeginAsDateTime(), ws.GetEndAsDateTime())
					}
				}
			}
		}
	}

	violations, err := uc.tkTemplateService.CheckPetition(ctx, req)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "tkTemplateService.CheckPetition", err)
	}

	return violations, nil
}

func (uc *UseCase) getPermission(
	correction *petition_correction_schedule_entity.PetitionCorrectionSchedule,
	user *domain.UserIdentity,
) *petition_change_schedule_dto.GetCorrectionScheduleResponse_Permission {

	respData := petition_change_schedule_dto.NewGetCorrectionScheduleResponse_Permission()

	for transitionID := range respData.Transitions {
		if err := correction.ExamTransitionPermission(transitionID, user); err != nil {
			continue
		}
		respData.SetTransition(transitionID)

	}

	for actionID := range respData.Actions {
		if err := correction.CheckActionPermission(actionID, user); err != nil {
			continue
		}
		respData.SetAction(actionID)

	}

	return respData
}
