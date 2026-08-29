package petition_exchange_shift_usecase

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/samber/lo"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_audit "github.com/winterkl/shift-compliance-engine/internal/domain/petition/audit"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	petition_exchange_shift_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/exchange_shift"
	petition_exchange_shift_dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/exchange_shift/dto"
	project_entity "github.com/winterkl/shift-compliance-engine/internal/domain/project/entity"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
	time_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/time"
)

const (
	pkgName              = "petition_exchange_shift_usecase"
	defaultMonthlyNormHr = 160.0
)

type UseCase struct {
	// Репозитории
	petitionRepo    iPetitionRepo
	shiftDayRepo    iShiftDayRepo
	shiftRepo       iShiftRepo
	employeeRepo    iEmployeeRepo
	projectLinkRepo iProjectLinkRepo

	// Юзкейсы
	petitionUC iPetitionUC

	// Вспомогательные сервисы и переменные
	trm          domain.TransactionManager
	audit        domain.Audit
	dispatcher   domain.Dispatcher
	logger       domain.Logger
	clientDomain string
}

func New(
	petitionRepo iPetitionRepo,
	shiftRepo iShiftRepo,
	shiftDayRepo iShiftDayRepo,
	employeeRepo iEmployeeRepo,
	projectLinkRepo iProjectLinkRepo,
	petitionUC iPetitionUC,
	trm domain.TransactionManager,
	audit domain.Audit,
	dispatcher domain.Dispatcher,
	logger domain.Logger,
	clientDomain string,
) *UseCase {
	return &UseCase{
		petitionRepo:    petitionRepo,
		shiftRepo:       shiftRepo,
		shiftDayRepo:    shiftDayRepo,
		employeeRepo:    employeeRepo,
		projectLinkRepo: projectLinkRepo,
		petitionUC:      petitionUC,
		trm:             trm,
		audit:           audit,
		dispatcher:      dispatcher,
		logger:          logger,
		clientDomain:    clientDomain,
	}
}

// GetExchangeInfo Новая заявка - заявка на обмен сменами
func (uc *UseCase) GetExchangeInfo(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExchangeShiftInfoRequest,
) (*petition_exchange_shift_dto.GetExchangeShiftInfoResponse, error) {

	const fnName = "GetExchangeInfo"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	day, err := uc.shiftDayRepo.GetByOperatorDate(ctx, reqData.EmployeeID, schedule_entity.TYPE_REAL, reqData.Date)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.GetByOperatorDate", err)
	}

	employee, err := uc.employeeRepo.Get(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	begin, end := time_utils.GetIntervalByTime(day.Day, time_utils.MonthStep)

	exchangeShifts, err := uc.petitionRepo.GetExchangeByPeriod(
		ctx,
		begin,
		end,
		reqData.EmployeeID,
		append(petition_entity.IntermediateStatuses, petition_entity.StatusApproved))
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeByPeriod", err)
	}

	limit, reservedLimit := getExchangeLimit(exchangeShifts, employee, &day)

	mapExistPetitionsUrl, err := uc.existPetitionsUrl(ctx, begin, end, reqData.EmployeeID)
	if err != nil {
		return nil, err
	}

	return petition_exchange_shift_dto.NewGetInfoExchangeResponse(limit, reservedLimit, &day, mapExistPetitionsUrl[day.Day]), nil
}

// CreateExchangeShift Создание заявки на обмен сменами
func (uc *UseCase) CreateExchangeShift(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.CreateExchangeShiftRequest,
) (*domain.IDResponse, error) {

	const fnName = "CreateExchangeShift"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	// День со сменой
	day, err := uc.shiftDayRepo.Get(ctx, reqData.ExchangeDay.ID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.Get", err)
	}

	// Создание графика на обмен
	ssDay := reqData.ExchangeDay.MapDay()
	exchangeScheduleShift := schedule_entity.NewScheduleShiftExchange(
		time.Time(reqData.ExchangeDay.Date),
		[]*schedule_entity.ScheduleShiftDay{ssDay},
		day.Shift.ProjectSchemeID,
		day.Shift.ProjectID,
		reqData.EmployeeID,
	)

	petition := reqData.ToPetitionEntity()

	err = uc.trm.Do(ctx, func(ctx context.Context) error {

		exchangeScheduleShift, err = uc.shiftRepo.StorePetitionV2(ctx, exchangeScheduleShift)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "shiftRepo.StorePetitionV2", err)
		}
		petition.ScheduleShifts = append(petition.ScheduleShifts, exchangeScheduleShift)

		err = uc.petitionRepo.CreatePetition(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePetition", err)
		}

		err = uc.petitionRepo.CreatePetitionScheduleShift(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePetitionScheduleShift", err)
		}

		err = uc.petitionRepo.CreateExchangeShift(ctx, reqData.ToPetitionExchangeEntity(petition.ID))
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreateExchangeShift", err)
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
		return nil, err
	}

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, petition.ID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeShift", err)
	}
	logEvent := petition_audit.NewCreateExchangeShiftAudit(exchangeShift, reqData.User.ID)
	if err = uc.audit.Create(ctx, logEvent); err != nil {
		uc.logger.Warning("PetitionScheduleUseCase - CreateExchangeShift - audit.Create", slog.Any("err", err))
	}

	return &domain.IDResponse{ID: petition.ID}, nil
}

// GetExistPetition Новая заявка - заявка на обмен сменами, проверка существующих заявок
func (uc *UseCase) GetExistPetition(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExistPetitionRequest,
) (*petition_exchange_shift_dto.GetExistPetitionResponse, error) {

	const fnName = "GetExistPetition"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	day, err := uc.shiftDayRepo.Get(ctx, reqData.ScheduleShiftDayID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.Get", err)
	}

	begin, end := time_utils.GetIntervalByTime(day.Day, time_utils.MonthStep)

	petitions, err := uc.petitionRepo.GetExchangeByPeriod(
		ctx,
		begin,
		end,
		reqData.EmployeeID,
		append(petition_entity.IntermediateStatuses, petition_entity.StatusApproved))
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "exchangeRepo.GetExchangeByPeriod", err)
	}

	employee, err := uc.employeeRepo.Get(ctx, reqData.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "employeeRepo.Get", err)
	}

	_, reservedLimit := getExchangeLimit(petitions, employee, &day)

	return petition_exchange_shift_dto.NewGetExistPetitionResponse(petitions, reqData.EmployeeID, day.Day, reservedLimit, uc.clientDomain), nil
}

func getExchangeLimit(exchangeShifts []*petition_exchange_shift_entity.PetitionExchangeShift, employee employee_entity.Employee, day *schedule_entity.ScheduleShiftDay) (*int, *int) {

	month := int(day.Day.Month())

	// Если нет записи лимитов оператора, то индивидуальные настройки не заданы, смотрим проектные
	eExchangeLimit := employee.GetLimitByMonth(month)
	if eExchangeLimit != nil {
		limit, reservedLimit := employee.GetReservedLimit(month, len(exchangeShifts))
		return limit, reservedLimit
	}

	if day.Shift != nil {
		var reservedPetitions int
		for ix := range exchangeShifts {
			authorShift := exchangeShifts[ix].Petition.ScheduleShifts[0]
			if authorShift.EmployeeID == employee.ID && authorShift.ProjectID == day.Shift.ProjectID {
				reservedPetitions++
			}
			for _, part := range exchangeShifts[ix].ExchangeParticipants {
				if part.ScheduleShift.EmployeeID == employee.ID && part.ScheduleShift.ProjectID == day.Shift.ProjectID {
					reservedPetitions++
				}
			}
		}
		limit, reservedLimit := day.Shift.Project.GetReservedLimit(month, reservedPetitions)
		return limit, reservedLimit
	}

	return nil, nil
}

func (uc *UseCase) existPetitionsUrl(ctx context.Context, beginAt, endAt time.Time, employeeID int) (map[time.Time]string, error) {

	const fnName = "existPetitionsUrl"

	exchangeShifts, err := uc.petitionRepo.GetExchangeByPeriod(
		ctx,
		beginAt,
		endAt,
		employeeID,
		petition_entity.IntermediateStatuses)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetExchangeByPeriod", err)
	}

	mapExistPetition := make(map[time.Time]string, len(exchangeShifts))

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

	return mapExistPetition, nil
}

func (uc *UseCase) GetExchangeShiftList(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExchangeShiftListRequest,
	pagination *paginate.Pagination,
) ([]*petition_exchange_shift_dto.GetExchangeShiftListResponse, error) {

	const fnName = "GetExchangeShiftList"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	// Приводим начало и конец интервалов, к началу и концу дня
	reqData.StartEndOfDay()

	exchangeShiftList, err := uc.petitionRepo.GetExchangeShiftList(ctx, reqData, pagination)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.petitionRepo.GetExchangeShiftList", err)
	}

	return petition_exchange_shift_dto.NewGetExchangeShiftListResponse(exchangeShiftList), nil
}

func (uc *UseCase) GetExchangeShift(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExchangeShiftRequest,
) (*petition_exchange_shift_dto.GetExchangeShiftResponse, error) {

	const fnName = "GetExchangeShift"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	exchangeShift, err := uc.petitionRepo.GetExchangeShift(ctx, reqData.ID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "repo.GetExchangeShift", err)
	}

	if err = uc.verifyUserAccess(ctx, reqData, exchangeShift); err != nil {
		return nil, err
	}

	// Разрешенные действия с заявкой
	actions := uc.getPermission(exchangeShift, reqData.User)

	operatorInfoMap, err := uc.getOperatorInfo(ctx, exchangeShift)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.getOperatorInfo", err)
	}

	return petition_exchange_shift_dto.NewGetExchangeShiftResponse(exchangeShift, reqData.User, actions, operatorInfoMap), nil
}

func (uc *UseCase) verifyUserAccess(
	ctx context.Context,
	reqData *petition_exchange_shift_dto.GetExchangeShiftRequest,
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift,
) error {

	const fnName = "verifyUserAccess"

	var projectIDs []int

	authorShift := exchangeShift.GetAuthorExchangeShift()
	if authorShift != nil && authorShift.ProjectID != 0 && reqData.User.ID == exchangeShift.OperatorID {
		projectLinks, err := uc.projectLinkRepo.GetLinks(ctx, authorShift.ProjectID)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "projectLinkRepo.GetLinks", err)
		}

		projectIDs = lo.Map(projectLinks, func(link *project_entity.ProjectLinkExchanges, _ int) int {
			return link.RelatedProjectID
		})

		projectIDs = append(projectIDs, authorShift.ProjectID)
	}

	return reqData.VerifyUserAccess(exchangeShift, projectIDs)
}

func (uc *UseCase) getOperatorInfo(
	ctx context.Context,
	exchangeShift *petition_exchange_shift_entity.PetitionExchangeShift,
) (map[int]*petition_exchange_shift_dto.ExchangeOperatorInfo, error) {

	const fnName = "getOperatorInfo"

	authorShift := exchangeShift.GetAuthorExchangeShift()
	if authorShift == nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "exchangeShift.GetAuthorExchangeShift", &apperrors.PetitionExchangeEmptyShift{})
	}

	authorDay := exchangeShift.GetAuthorExchangeDay()
	if authorDay == nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "exchangeShift.GetAuthorExchangeDay", &apperrors.PetitionExchangeEmptyShift{})
	}

	operatorInfoMap := make(map[int]*petition_exchange_shift_dto.ExchangeOperatorInfo)

	rate := uc.getProductRate(exchangeShift.Petition.Author)

	// Если заявка еще без откликов или отменена без подтверждённого отклика, тогда считать exchangeTotalHours нет смысла
	var exchangeDayOperator *schedule_entity.ScheduleShiftDay
	if exchangeShift.Petition.StatusID != petition_entity.StatusWaitingExchange {
		for _, part := range exchangeShift.ExchangeParticipants {
			if part.StatusID == petition_exchange_shift_entity.AcceptedExchangeStatus {
				exchangeDayOperator = part.ScheduleShift.Days[0]
			}
		}
	}

	// Считаем часы автора
	totalHours, exchangeTotalHours, err := uc.getExchangeTotalHours(ctx, exchangeShift.Petition.AuthorID,
		authorDay, exchangeDayOperator)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.getExchangeTotalHours[author]", err)
	}

	operatorInfoMap[exchangeShift.Petition.AuthorID] = petition_exchange_shift_dto.NewExchangeOperatorInfo(
		exchangeShift.Petition.Author,
		authorShift.Project,
		rate,
		totalHours,
		exchangeTotalHours)

	for _, part := range exchangeShift.ExchangeParticipants {

		rate = uc.getProductRate(part.ScheduleShift.Employee)

		// Считаем часы оператора(всегда считаем exchangeTotalHours, ибо у нас есть смена автора)
		totalHours, exchangeTotalHours, err = uc.getExchangeTotalHours(ctx, part.ScheduleShift.EmployeeID,
			part.ScheduleShift.Days[0], authorDay)
		if err != nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "uc.getExchangeTotalHours[participant]", err)
		}

		operatorInfoMap[part.ScheduleShift.EmployeeID] = petition_exchange_shift_dto.NewExchangeOperatorInfo(
			part.ScheduleShift.Employee,
			part.ScheduleShift.Project,
			rate,
			totalHours,
			exchangeTotalHours)
	}

	return operatorInfoMap, nil
}

func (uc *UseCase) getProductRate(op *employee_entity.Employee) int {
	if op == nil {
		return 0
	}
	return int(defaultMonthlyNormHr * op.GetFte())
}

func (uc *UseCase) getExchangeTotalHours(
	ctx context.Context,
	operatorID int,
	day,
	exchangeDay *schedule_entity.ScheduleShiftDay,
) (float64, *float64, error) {

	var totalHours float64
	var exchangeTotalHours *float64

	begin, end := time_utils.GetIntervalByTime(day.Day, time_utils.MonthStep)
	dates := period.CreatePeriod(begin, end)
	realShifts, err := uc.shiftDayRepo.FindByOperatorDates(ctx, operatorID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return totalHours, exchangeTotalHours, err
	}

	for ix := range realShifts {
		totalHours += realShifts[ix].GetDuration()
	}

	if exchangeDay != nil {
		hours := -day.GetDuration()
		if day.Day.Month() == exchangeDay.Day.Month() {
			hours += exchangeDay.GetDuration()
		}
		exchangeTotalHours = new(totalHours + hours)
	}

	return totalHours, exchangeTotalHours, nil
}

func (uc *UseCase) getPermission(
	exchange *petition_exchange_shift_entity.PetitionExchangeShift,
	user *domain.UserIdentity) *petition_exchange_shift_dto.GetExchangeShiftResponse_Permission {

	respData := petition_exchange_shift_dto.NewGetExchangeShiftResponse_Permission()

	for transitionID := range respData.Transitions {
		if err := exchange.ExamTransitionPermission(transitionID, user); err != nil {
			continue
		}
		respData.SetTransition(transitionID)

	}

	for actionID := range respData.Actions {
		if err := exchange.CheckActionPermission(actionID, user); err != nil {
			continue
		}
		respData.SetAction(actionID)

	}

	return respData
}
