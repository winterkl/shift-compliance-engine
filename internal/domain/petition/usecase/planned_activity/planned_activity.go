package petition_planned_activity_usecase

import (
	"context"
	"time"

	"github.com/samber/lo"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity/planned_activity"
	dto "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/dto"
	planned_activity_event "github.com/winterkl/shift-compliance-engine/internal/domain/petition/models/planned_activity/event"
	schedule_entity "github.com/winterkl/shift-compliance-engine/internal/domain/schedule/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/period"
)

const pkgName = "petition_planned_activity_usecase"

type UseCase struct {
	// Репозитории
	petitionRepo iPetitionRepo
	shiftDayRepo iShiftDayRepo
	employeeRepo iEmployeeRepo
	wsRepo       iWorkShiftRepo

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
	// Репозитории
	petitionRepo iPetitionRepo,
	shiftDayRepo iShiftDayRepo,
	employeeRepo iEmployeeRepo,
	wsRepo iWorkShiftRepo,

	// Юзкейсы
	petitionUC iPetitionUC,
	trm domain.TransactionManager,
	audit domain.Audit,
	dispatcher domain.Dispatcher,
	logger domain.Logger,
	clientDomain string,
) *UseCase {
	return &UseCase{
		petitionRepo: petitionRepo,
		shiftDayRepo: shiftDayRepo,
		employeeRepo: employeeRepo,
		wsRepo:       wsRepo,
		petitionUC:   petitionUC,
		trm:          trm,
		audit:        audit,
		dispatcher:   dispatcher,
		logger:       logger,
		clientDomain: clientDomain,
	}
}

func (uc *UseCase) CheckEmployeeScheme(
	ctx context.Context,
	reqData *dto.CheckEmployeeSchemeRequest,
) (*dto.CheckEmployeeSchemeResponse, error) {

	const fnName = "CheckEmployeeScheme"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	mapMessage := make(map[dto.MessageKey][]*dto.MessageInfo)
	untestedEmp := reqData.EmployeeIDList

	if len(untestedEmp) != 0 {
		shiftDayReal, err := uc.shiftDayRepo.FindByOperators(ctx, untestedEmp, reqData.SetStartDateToStartDay(),
			reqData.SetEndDateToEndDay(), schedule_entity.TYPE_REAL)
		if err != nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperators", err)
		}

		// Проверяем расписание сотрудника. Получаем операторов с расписанием
		mapMessage, untestedEmp = planned_activity_event.CheckEmployeeShiftRealDay(untestedEmp, shiftDayReal, mapMessage)

		if len(untestedEmp) != 0 {

			// Проверяем тип дня сотрудника. Получаем работающих операторов
			mapMessage, untestedEmp = planned_activity_event.CheckEmpDayType(untestedEmp, shiftDayReal, mapMessage)

			if len(untestedEmp) != 0 {

				// Проверяем попадает ли запланированная деятельность в смену оператора
				mapMessage, untestedEmp, err = uc.checkEmpWorkShift(ctx, reqData, untestedEmp, mapMessage)
				if err != nil {
					return nil, err
				}

				if len(untestedEmp) != 0 {
					var dates = []time.Time{
						reqData.End.AddDate(0, 0, -1).Truncate(24 * time.Hour),
						reqData.End.Truncate(24 * time.Hour),
					}

					// Проверяем есть ли другое событие на этот интервал
					for ix := range untestedEmp {
						mapMessage, err = uc.checkEventExist(ctx, reqData, untestedEmp[ix], dates, mapMessage)
						if err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}

	return dto.NewCheckEmployeeSchemeResponse(mapMessage), nil
}

func (uc *UseCase) checkEventExist(
	ctx context.Context,
	reqData *dto.CheckEmployeeSchemeRequest,
	empID int,
	dates []time.Time,
	mapMessage map[dto.MessageKey][]*dto.MessageInfo,
) (map[dto.MessageKey][]*dto.MessageInfo, error) {

	const fnName = "checkEventExist"

	// Получаем график работы оператора
	operatorRealDays, err := uc.shiftDayRepo.FindByOperatorDates(ctx, empID, schedule_entity.TYPE_REAL, dates)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
	}

	planned_activity_event.CheckTransitionShift(operatorRealDays, reqData.End.Truncate(24*time.Hour))

	mapMessage = planned_activity_event.CheckEventExist(operatorRealDays[len(operatorRealDays)-1],
		period.To5(reqData.Begin), period.To5(reqData.End)-1, mapMessage)

	return mapMessage, nil
}

func (uc *UseCase) checkEmpWorkShift(
	ctx context.Context,
	reqData *dto.CheckEmployeeSchemeRequest,
	untestedEmp []int,
	mapMessage map[dto.MessageKey][]*dto.MessageInfo,
) (map[dto.MessageKey][]*dto.MessageInfo, []int, error) {

	const fnName = "checkEmpWorkShift"

	var dates = []time.Time{
		reqData.End.AddDate(0, 0, -1).Truncate(24 * time.Hour),
		reqData.Begin.Truncate(24 * time.Hour),
	}
	var empIDs []int
	for ix := range untestedEmp {
		// Получаем график работы оператора
		operatorRealDays, err := uc.shiftDayRepo.FindByOperatorDates(ctx, untestedEmp[ix], schedule_entity.TYPE_REAL, dates)
		if err != nil {
			return mapMessage, nil, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
		}

		planned_activity_event.CheckTransitionShift(operatorRealDays, reqData.End)

		empWSDiff := planned_activity_event.CheckEmpWS(operatorRealDays[len(operatorRealDays)-1], period.To5(reqData.Begin),
			period.To5(reqData.End)-1)
		if empWSDiff != 0 {
			empIDs = append(empIDs, empWSDiff)
		}
	}
	if len(empIDs) > 0 {
		mapMessage[dto.MessageWorkShift] = planned_activity_event.CreateMessageInfoList(empIDs)
	}

	untestedEmp = lo.Filter(untestedEmp, func(item int, _ int) bool {
		return !lo.Contains(empIDs, item)
	})

	return mapMessage, untestedEmp, nil
}

func (uc *UseCase) CreatePlannedActivity(ctx context.Context, reqData *dto.CreatePlannedActivityRequest) (int, error) {

	const fnName = "CreatePlannedActivity"

	if err := reqData.Validate(); err != nil {
		return 0, err
	}

	petition := reqData.ToPetitionEntity()

	err := uc.trm.Do(ctx, func(ctx context.Context) error {

		err := uc.petitionRepo.CreatePetition(ctx, petition)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePetition", err)
		}

		paEventList := reqData.ToPlannedActivityEntity(petition.ID)

		err = uc.petitionRepo.CreatePlannedActivity(ctx, paEventList)
		if err != nil {
			return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.CreatePlannedActivity", err)
		}

		return err
	})

	if err != nil {
		return 0, err
	}

	return petition.ID, err
}
func (uc *UseCase) GetPlannedActivityList(
	ctx context.Context,
	reqData *dto.GetPlannedActivityListRequest,
	pagination *paginate.Pagination,
) ([]*dto.GetPlannedActivityListResponse, error) {

	const fnName = "GetPlannedActivityList"

	plannedActivityList, err := uc.petitionRepo.GetPlannedActivityList(ctx, reqData, pagination)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivityList", err)
	}

	return dto.NewGetPlannedActivityListResponse(plannedActivityList), nil
}

func (uc *UseCase) GetPlannedActivity(ctx context.Context, reqData *dto.GetPlannedActivityRequest) (*dto.GetPlannedActivityResponse, error) {

	const fnName = "GetPlannedActivity"

	plannedActivity, err := uc.petitionRepo.GetPlannedActivity(ctx, reqData.PetitionID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.GetPlannedActivity", err)
	}

	// Разрешенные действия с заявкой
	actions := uc.getPermission(plannedActivity, reqData.User)

	messagesMap, err := uc.prepareMessages(ctx, plannedActivity)
	if err != nil {
		return nil, err
	}

	return dto.NewGetPlannedActivityResponse(plannedActivity, actions, reqData.User, messagesMap), nil
}

func (uc *UseCase) DeletePlannedActivity(ctx context.Context, reqData *dto.DeletePlannedActivityRequest) error {
	const fnName = "DeletePlannedActivity"

	if err := uc.petitionRepo.DeletePlannedActivityEmployee(ctx, reqData); err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "petitionRepo.DeletePlannedActivityEmployee", err)
	}

	return nil
}

func (uc *UseCase) prepareMessages(
	ctx context.Context,
	plannedActivity *entity.PetitionPlannedActivity,
) (map[int][]*dto.WarningMessageData, error) {
	const fnName = "prepareMessages"

	messagesMap := make(map[int][]*dto.WarningMessageData)

	for ix := range plannedActivity.PlannedActivityEvents {

		var dates = []time.Time{
			plannedActivity.PlannedActivityEvents[ix].End.AddDate(0, 0, -1).Truncate(24 * time.Hour),
			plannedActivity.PlannedActivityEvents[ix].End.Truncate(24 * time.Hour),
		}

		for _, employee := range plannedActivity.PlannedActivityEvents[ix].Employees {

			// Получаем график работы операторов
			operatorRealDays, err := uc.shiftDayRepo.FindByOperatorDates(ctx, employee.ID, schedule_entity.TYPE_REAL, dates)
			if err != nil {
				return messagesMap, error_utils.NewWrapLogError(pkgName, fnName, "shiftDayRepo.FindByOperatorDates", err)
			}

			// Создаём сообщения о пересечениях деятельности со сменой
			data := planned_activity_event.PreparePlannedActivityEventData(
				operatorRealDays,
				plannedActivity.PlannedActivityEvents[ix],
				employee,
				plannedActivity.Petition.StatusID)

			messagesMap[plannedActivity.PlannedActivityEvents[ix].ID] =
				append(messagesMap[plannedActivity.PlannedActivityEvents[ix].ID], data.WarningMessageData)
		}
	}

	return messagesMap, nil
}

func (uc *UseCase) getPermission(
	plannedActivity *entity.PetitionPlannedActivity,
	user *domain.UserIdentity,
) *dto.GetPlannedActivityResponse_Permission {

	respData := dto.NewGetPlannedActivityResponse_Permission()

	for transitionID := range respData.Transitions {
		if err := plannedActivity.ExamTransitionPermission(transitionID, user); err != nil {
			continue
		}
		respData.SetTransition(transitionID)

	}

	for actionID := range respData.Actions {
		if err := plannedActivity.CheckActionPermission(actionID, user); err != nil {
			continue
		}
		respData.SetAction(actionID)

	}

	return respData
}
