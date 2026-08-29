package models

import (
	"context"
	"errors"
	"fmt"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"math"

	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	error_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/error"
)

const pkgName = "tk_template_service"

// TKTemplateService движок проверок ТК
type TKTemplateService struct {
	repo         ITKTemplateRepository
	employeeRepo IEmployeeRepository
	// resolver собирает полный контекст проверки
	resolver IContextResolver
	// rules полный набор правил для общей проверки
	rules []IRule
	// petitionRules урезанный набор правил для сценария обработки и создания заявок
	petitionRules []IRule
}

func NewTKTemplateService(repo ITKTemplateRepository,
	employeeRepo IEmployeeRepository) *TKTemplateService {
	service := &TKTemplateService{
		repo:         repo,
		employeeRepo: employeeRepo,
	}

	service.resolver = NewContextResolver(repo, employeeRepo)
	service.rules = []IRule{
		NewShiftDurationRule(),
		NewInterShiftRestRule(),
		NewHoursPerWeekRule(),
		NewContinuousRestRule(),
		NewMonthBalanceRule(),
	}
	service.petitionRules = []IRule{
		NewShiftDurationRule(),
		NewInterShiftRestRule(),
	}

	return service
}

// Check полная проверка ТК (все подключенные правила)
func (service *TKTemplateService) Check(ctx context.Context, req *CheckRequest) ([]*Violation, error) {
	return service.runCheck(ctx, req, service.rules)
}

// CheckPetition проверка для сценария обработки и создания заявок
func (service *TKTemplateService) CheckPetition(ctx context.Context, req *CheckRequest) ([]*Violation, error) {
	return service.runCheck(ctx, req, service.petitionRules)
}

// CheckBatchPetitionResult результат проверки конкретного элемента батча
type CheckBatchPetitionResult struct {
	Index      int
	Violations []*Violation
}

// CheckBatchPetition быстрая батч-проверка заявок
func (service *TKTemplateService) CheckBatchPetition(ctx context.Context, items []*CheckBatchItem) ([]CheckBatchPetitionResult, error) {
	const fnName = "CheckBatchPetition"

	if len(items) == 0 {
		return nil, nil
	}

	// Подготавливаем сотрудников (догружаем, если нет TKTypeID)
	empIDs := make([]int, 0, len(items))
	for _, item := range items {
		if item.Request == nil {
			continue
		}
		if (item.Employee == nil || item.Employee.TKTypeID <= 0) && item.Request.EmployeeID > 0 {
			emp, err := service.employeeRepo.Get(ctx, item.Request.EmployeeID)
			if err != nil {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.employeeRepo.Get", err)
			}
			item.Employee = &emp
		}
		if item.Employee != nil && item.Employee.TKTypeID > 0 {
			empIDs = append(empIDs, item.Employee.ID)
		}
	}

	// Батч-загрузка персональных шаблонов за 1 запрос
	empTemplatesMap, err := service.repo.GetEmployeeTKTemplates(ctx, empIDs)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetEmployeeTKTemplates", err)
	}

	// Локальные кэши на время батча
	projectTemplatesCache := make(map[projectTemplateKey]*tk_template_entity.TKProjectTemplate)
	baseTemplatesCache := make(map[int]*tk_template_entity.TKTemplate)

	var results []CheckBatchPetitionResult

	// Выполняем проверку только petitionRules
	for idx, item := range items {
		req := item.Request
		operator := item.Employee

		if req == nil || operator == nil || operator.TKTypeID <= 0 {
			continue
		}

		typeID := operator.TKTypeID
		empTemplate := empTemplatesMap[operator.ID]

		// Кэш проектного шаблона
		pKey := projectTemplateKey{typeID: typeID, projectID: req.ProjectID}
		projectTemplate, ok := projectTemplatesCache[pKey]
		if !ok {
			tpl, err := service.repo.GetProjectTKTemplate(ctx, typeID, req.ProjectID)
			if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetProjectTKTemplate", err)
			}
			projectTemplatesCache[pKey] = tpl
			projectTemplate = tpl
		}

		// Кэш базового шаблона
		baseTemplate, ok := baseTemplatesCache[typeID]
		if !ok {
			tpl, err := service.repo.GetTKTemplate(ctx, typeID)
			if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetTKTemplate", err)
			}
			baseTemplatesCache[typeID] = tpl
			baseTemplate = tpl
		}

		effectiveSetting := resolveSetting(empTemplate, projectTemplate, baseTemplate)
		if effectiveSetting == nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "resolveSetting", fmt.Errorf("tk setting not resolved"))
		}

		normalizedShifts := req.PrepareShiftList()
		calendar := BuildCalendarContext(req, normalizedShifts)

		evalCtx := &EvaluationContext{
			Request:          req,
			Operator:         operator,
			TKTypeID:         typeID,
			TargetMode:       req.IsTarget,
			ProductionRate:   calcProductionRate(req.ProjectRate, operator.GetFte()),
			Shifts:           normalizedShifts,
			Calendar:         calendar,
			EffectiveSetting: effectiveSetting,
			// Для заявок MonthBalanceLimits не нужны
		}

		// Прогоняем ТОЛЬКО petitionRules
		var violations []*Violation
		for _, rule := range service.petitionRules {
			ruleViolations, ruleErr := rule.Check(evalCtx)
			if ruleErr != nil {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "rule.Check", ruleErr)
			}
			if len(ruleViolations) > 0 {
				violations = append(violations, ruleViolations...)
			}
		}

		if len(violations) > 0 {
			results = append(results, CheckBatchPetitionResult{
				Index:      idx,
				Violations: violations,
			})
		}
	}

	return results, nil
}

// CheckBatchItem входные данные для пакетной проверки
type CheckBatchItem struct {
	Request  *CheckRequest
	Employee *employee_entity.Employee
}

// Ключи для локального кэша внутри одного батча
type projectTemplateKey struct {
	typeID    int
	projectID int
}

type workBalanceKey struct {
	settingID int
	year      int
}

// CheckBatch полная пакетная проверка ТК (все подключенные правила)
func (service *TKTemplateService) CheckBatch(ctx context.Context, items []*CheckBatchItem) (map[int][]*Violation, error) {
	const fnName = "CheckBatch"

	if len(items) == 0 {
		return make(map[int][]*Violation), nil
	}

	// Подготавливаем сотрудников: если сотрудник не передан, догружаем его через репозиторий
	// и собираем список ID для пакетной загрузки персональных шаблонов ТК
	empIDs := make([]int, 0, len(items))
	for _, item := range items {
		if item.Request == nil {
			continue
		}

		// проверяем и на nil, и на TKTypeID <= 0
		if (item.Employee == nil || item.Employee.TKTypeID <= 0) && item.Request.EmployeeID > 0 {
			emp, err := service.employeeRepo.Get(ctx, item.Request.EmployeeID)
			if err != nil {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.employeeRepo.Get", err)
			}
			item.Employee = &emp
		}

		if item.Employee != nil && item.Employee.TKTypeID > 0 {
			empIDs = append(empIDs, item.Employee.ID)
		}
	}

	// Батч-загрузка ВСЕХ персональных шаблонов сотрудников за ОДИН запрос к БД
	empTemplatesMap, err := service.repo.GetEmployeeTKTemplates(ctx, empIDs)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetEmployeeTKTemplates", err)
	}

	// Локальные in-memory кэши на время выполнения батча.
	// Исключают дублирующие запросы в БД для одинаковых TKTypeID, ProjectID и SettingID.
	projectTemplatesCache := make(map[projectTemplateKey]*tk_template_entity.TKProjectTemplate)
	baseTemplatesCache := make(map[int]*tk_template_entity.TKTemplate)
	workBalanceCache := make(map[workBalanceKey]map[string]*tk_template_entity.TKSettingWorkBalance)

	result := make(map[int][]*Violation, len(items))

	// Обработка каждого сотрудника
	for _, item := range items {
		req := item.Request
		operator := item.Employee

		if req == nil || operator == nil || operator.TKTypeID <= 0 {
			continue
		}

		if err := req.Validate(); err != nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "req.Validate", err)
		}

		typeID := operator.TKTypeID

		// Получаем персональный шаблон из предварительно загруженной мапы
		empTemplate := empTemplatesMap[operator.ID]

		// Получаем проектный шаблон с кэшированием по паре (typeID, projectID)
		pKey := projectTemplateKey{typeID: typeID, projectID: req.ProjectID}
		projectTemplate, ok := projectTemplatesCache[pKey]
		if !ok {
			tpl, err := service.repo.GetProjectTKTemplate(ctx, typeID, req.ProjectID)
			if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetProjectTKTemplate", err)
			}
			projectTemplatesCache[pKey] = tpl
			projectTemplate = tpl
		}

		// Получаем базовый шаблон с кэшированием по typeID
		baseTemplate, ok := baseTemplatesCache[typeID]
		if !ok {
			tpl, err := service.repo.GetTKTemplate(ctx, typeID)
			if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetTKTemplate", err)
			}
			baseTemplatesCache[typeID] = tpl
			baseTemplate = tpl
		}

		// Применяем приоритет настроек: employee -> project -> base
		effectiveSetting := resolveSetting(empTemplate, projectTemplate, baseTemplate)
		if effectiveSetting == nil {
			return nil, error_utils.NewWrapLogError(pkgName, fnName, "resolveSetting", fmt.Errorf("tk setting is not resolved for employee %d", operator.ID))
		}

		normalizedShifts := req.PrepareShiftList()
		calendar := BuildCalendarContext(req, normalizedShifts)

		// Получаем лимиты баланса выработки с кэшированием по паре (settingID, year)
		limits := make(map[string]*tk_template_entity.TKSettingWorkBalance)
		for _, year := range calendar.uniqueYears() {
			wbKey := workBalanceKey{settingID: effectiveSetting.ID, year: year}
			yearLimits, ok := workBalanceCache[wbKey]
			if !ok {
				wbItems, err := service.repo.GetWorkBalance(ctx, effectiveSetting.ID, year)
				if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
					return nil, error_utils.NewWrapLogError(pkgName, fnName, "service.repo.GetWorkBalance", err)
				}
				yearLimits = make(map[string]*tk_template_entity.TKSettingWorkBalance, len(wbItems))
				for ix := range wbItems {
					yearLimits[monthKey(wbItems[ix].Year, wbItems[ix].Month)] = wbItems[ix]
				}
				workBalanceCache[wbKey] = yearLimits
			}
			for k, v := range yearLimits {
				limits[k] = v
			}
		}

		evalCtx := &EvaluationContext{
			Request:            req,
			Operator:           operator,
			TKTypeID:           typeID,
			TargetMode:         req.IsTarget,
			ProductionRate:     calcProductionRate(req.ProjectRate, operator.GetFte()),
			Shifts:             normalizedShifts,
			Calendar:           calendar,
			EffectiveSetting:   effectiveSetting,
			MonthBalanceLimits: limits,
		}

		// Выполняем проверку правил ТК
		var violations []*Violation
		for _, rule := range service.rules {
			ruleViolations, ruleErr := rule.Check(evalCtx)
			if ruleErr != nil {
				return nil, error_utils.NewWrapLogError(pkgName, fnName, "rule.Check", ruleErr)
			}
			if len(ruleViolations) > 0 {
				violations = append(violations, ruleViolations...)
			}
		}

		if len(violations) > 0 {
			result[req.EmployeeID] = violations
		}
	}

	return result, nil
}

// runCheck общий цикл выполнения правил по собранному контексту.
func (service *TKTemplateService) runCheck(ctx context.Context, req *CheckRequest, rules []IRule) ([]*Violation, error) {
	const fnName = "runCheck"

	if req == nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "", fmt.Errorf("check request is nil"))
	}

	evalCtx, err := service.resolver.Resolve(ctx, req)
	if err != nil {
		return nil, err
	}
	if evalCtx.SkipCheck {
		return []*Violation{}, nil
	}

	violations := make([]*Violation, 0, len(rules))
	for ix := range rules {
		ruleViolations, ruleErr := rules[ix].Check(evalCtx)
		if ruleErr != nil {
			return nil, ruleErr
		}
		if len(ruleViolations) > 0 {
			violations = append(violations, ruleViolations...)
		}
	}

	return violations, nil
}

// checkContextResolver отвечает за сбор данных для правил.
type checkContextResolver struct {
	repo         ITKTemplateRepository
	employeeRepo IEmployeeRepository
}

// NewContextResolver создает резолвер контекста проверки.
func NewContextResolver(repo ITKTemplateRepository,
	employeeRepo IEmployeeRepository) IContextResolver {
	return &checkContextResolver{
		repo:         repo,
		employeeRepo: employeeRepo,
	}
}

// Resolve определяет ТК-тип оператора, подбирает настройки и подготавливает календарные данные.
func (r *checkContextResolver) Resolve(ctx context.Context, req *CheckRequest) (*EvaluationContext, error) {

	const fnName = "Resolve"

	if err := req.Validate(); err != nil {
		return nil, err
	}

	operator, err := r.employeeRepo.Get(ctx, req.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "r.employeeRepo.Get", err)
	}
	// Если у сотрудника не указан ТК-тип, проверка не выполняется.
	if operator.TKTypeID <= 0 {
		return &EvaluationContext{SkipCheck: true}, nil
	}

	typeID := operator.TKTypeID

	employeeTemplate, err := r.getEmployeeTemplate(ctx, req.EmployeeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "r.getEmployeeTemplate", err)
	}

	projectTemplate, err := r.getProjectTemplate(ctx, typeID, req.ProjectID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "r.getProjectTemplate", err)
	}

	baseTemplate, err := r.getBaseTemplate(ctx, typeID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "r.getBaseTemplate", err)
	}

	ctxData := &EvaluationContext{
		Request:        req,
		Operator:       &operator,
		TKTypeID:       typeID,
		TargetMode:     req.IsTarget,
		ProductionRate: calcProductionRate(req.ProjectRate, operator.GetFte()),
	}
	normalizedShifts := req.PrepareShiftList()
	ctxData.Shifts = normalizedShifts
	// Календарные агрегации считаем один раз, чтобы правила их переиспользовали.
	ctxData.Calendar = BuildCalendarContext(req, normalizedShifts)

	// Приоритет настроек: employee -> project -> base.
	ctxData.EffectiveSetting = resolveSetting(employeeTemplate, projectTemplate, baseTemplate)
	if ctxData.EffectiveSetting == nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "resolveSetting", fmt.Errorf("tk setting is not resolved"))
	}
	ctxData.MonthBalanceLimits, err = r.getMonthBalanceLimits(ctx, ctxData.EffectiveSetting.ID, ctxData.Calendar)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "r.getMonthBalanceLimits", err)
	}

	return ctxData, nil
}

// resolveSetting применяет приоритет источников настроек ТК.
func resolveSetting(employeeTemplate *tk_template_entity.TKEmployeeTemplate,
	projectTemplate *tk_template_entity.TKProjectTemplate,
	baseTemplate *tk_template_entity.TKTemplate) *tk_template_entity.TKSetting {
	if employeeTemplate != nil && employeeTemplate.TKSetting != nil {
		return employeeTemplate.TKSetting
	}
	if projectTemplate != nil && projectTemplate.TKSetting != nil {
		return projectTemplate.TKSetting
	}
	if baseTemplate != nil && baseTemplate.TKSetting != nil {
		return baseTemplate.TKSetting
	}

	return nil
}

// getEmployeeTemplate возвращает персональные настройки ТК сотрудника.
func (r *checkContextResolver) getEmployeeTemplate(ctx context.Context, employeeID int) (*tk_template_entity.TKEmployeeTemplate, error) {
	if employeeID <= 0 {
		return nil, nil
	}

	tpl, err := r.repo.GetEmployeeTKTemplate(ctx, employeeID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return nil, err
	}

	return tpl, nil
}

// getProjectTemplate возвращает проектные настройки ТК для типа сотрудника.
func (r *checkContextResolver) getProjectTemplate(ctx context.Context, typeID, projectID int) (*tk_template_entity.TKProjectTemplate, error) {
	if typeID <= 0 || projectID <= 0 {
		return nil, nil
	}

	tpl, err := r.repo.GetProjectTKTemplate(ctx, typeID, projectID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return nil, err
	}

	return tpl, nil
}

// getBaseTemplate возвращает базовый шаблон ТК по типу сотрудника.
func (r *checkContextResolver) getBaseTemplate(ctx context.Context, typeID int) (*tk_template_entity.TKTemplate, error) {
	if typeID <= 0 {
		return nil, nil
	}

	tpl, err := r.repo.GetTKTemplate(ctx, typeID)
	if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
		return nil, err
	}

	return tpl, nil
}

func (r *checkContextResolver) getMonthBalanceLimits(ctx context.Context, settingID int, calendar *CalendarContext) (map[string]*tk_template_entity.TKSettingWorkBalance, error) {
	limits := make(map[string]*tk_template_entity.TKSettingWorkBalance)
	if settingID <= 0 {
		return limits, nil
	}

	years := calendar.uniqueYears()
	for _, year := range years {
		items, err := r.repo.GetWorkBalance(ctx, settingID, year)
		if err != nil && !errors.Is(err, &apperrors.TKTemplateTypeNotFound{}) {
			return nil, err
		}
		for ix := range items {
			key := monthKey(items[ix].Year, items[ix].Month)
			limits[key] = items[ix]
		}
	}

	return limits, nil
}

func calcProductionRate(projectRate int, fte float64) float64 {
	if projectRate <= 0 || fte <= 0 {
		return 0
	}

	return math.Ceil(float64(projectRate) * fte)
}
