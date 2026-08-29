package models

import (
	"context"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tk_template_entity "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/entity"
	"github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models/mocks"
	"go.uber.org/mock/gomock"
)

func TestTKTemplateService_Check_GoldenMarch2026(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	req := NewCheckRequest(10, 99, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	setting := &tk_template_entity.TKSetting{
		ID:             500,
		ShiftDuration:  new(8),
		InterShiftRest: new(15),
		HoursPerWeek:   new(40),
		ContinuousRest: new(40),
	}
	workBalance := []*tk_template_entity.TKSettingWorkBalance{
		{
			TKSettingID: setting.ID,
			Year:        2026,
			Month:       int(time.March),
			OverHours:   new(30),
			UnderHours:  new(30),
		},
	}

	tc.employeeRepo.EXPECT().Get(ctx, req.EmployeeID).Return(employee_entity.Employee{
		ID:       req.EmployeeID,
		TKTypeID: 1,
		Fte:      "1",
	}, nil)
	tc.tkRepo.EXPECT().GetEmployeeTKTemplate(ctx, req.EmployeeID).Return(nil, nil)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 1, req.ProjectID).Return(nil, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 1).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    1,
		TKSettingID: setting.ID,
		TKSetting:   setting,
	}, nil)
	tc.tkRepo.EXPECT().GetWorkBalance(ctx, setting.ID, 2026).Return(workBalance, nil)

	violations, err := tc.service.Check(ctx, req)
	require.NoError(t, err)

	got := groupViolationsByCode(violations)
	assert.Len(t, got[ViolationCodeShiftDuration], 15)
	assert.Len(t, got[ViolationCodeInterShiftRest], 0)
	assert.Len(t, got[ViolationCodeHoursPerWeek], 2)
	assert.Len(t, got[ViolationCodeContinuousRest], 0)
	assert.Len(t, got[ViolationCodeOverHoursMonth], 1)
	assert.Len(t, got[ViolationCodeUnderHoursMonth], 0)

	for ix := range got[ViolationCodeShiftDuration] {
		assert.Equal(t, 8.0, got[ViolationCodeShiftDuration][ix].Norm)
		assert.Equal(t, 9.0, got[ViolationCodeShiftDuration][ix].Violation)
		assert.False(t, got[ViolationCodeShiftDuration][ix].IsCancel)
	}
	for ix := range got[ViolationCodeHoursPerWeek] {
		assert.Equal(t, 40.0, got[ViolationCodeHoursPerWeek][ix].Norm)
	}
	assert.Equal(t, 30.0, got[ViolationCodeOverHoursMonth][0].Norm)
}

func TestTKTemplateService_CheckPetition_OnlyPetitionRules(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	req := NewCheckRequest(10, 99, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	setting := &tk_template_entity.TKSetting{
		ID:             700,
		ShiftDuration:  new(8),
		InterShiftRest: new(15),
		HoursPerWeek:   new(40),
		ContinuousRest: new(40),
	}
	tc.employeeRepo.EXPECT().Get(ctx, req.EmployeeID).Return(employee_entity.Employee{
		ID:       req.EmployeeID,
		TKTypeID: 1,
		Fte:      "1",
	}, nil)
	tc.tkRepo.EXPECT().GetEmployeeTKTemplate(ctx, req.EmployeeID).Return(nil, nil)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 1, req.ProjectID).Return(nil, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 1).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    1,
		TKSettingID: setting.ID,
		TKSetting:   setting,
	}, nil)
	tc.tkRepo.EXPECT().GetWorkBalance(ctx, setting.ID, 2026).Return([]*tk_template_entity.TKSettingWorkBalance{}, nil)

	violations, err := tc.service.CheckPetition(ctx, req)
	require.NoError(t, err)

	got := groupViolationsByCode(violations)
	assert.Len(t, got[ViolationCodeShiftDuration], 15)
	assert.Len(t, got[ViolationCodeInterShiftRest], 0)
	assert.Len(t, got[ViolationCodeHoursPerWeek], 0)
	assert.Len(t, got[ViolationCodeContinuousRest], 0)
	assert.Len(t, got[ViolationCodeOverHoursMonth], 0)
	assert.Len(t, got[ViolationCodeUnderHoursMonth], 0)
}

func TestTKTemplateService_Check_SkipWhenNoTKType(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	req := NewCheckRequest(10, 99, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	tc.employeeRepo.EXPECT().Get(ctx, req.EmployeeID).Return(employee_entity.Employee{
		ID:       req.EmployeeID,
		TKTypeID: 0,
		Fte:      "1",
	}, nil)

	violations, err := tc.service.Check(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, violations)
}

func TestTKTemplateService_Check_ResolvePriorityEmployeeOverProjectAndBase(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	req := NewCheckRequest(10, 99, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	baseSetting := &tk_template_entity.TKSetting{ID: 1, ShiftDuration: new(12)}
	projectSetting := &tk_template_entity.TKSetting{ID: 2, ShiftDuration: new(10)}
	employeeSetting := &tk_template_entity.TKSetting{ID: 3, ShiftDuration: new(8)}

	tc.employeeRepo.EXPECT().Get(ctx, req.EmployeeID).Return(employee_entity.Employee{
		ID:       req.EmployeeID,
		TKTypeID: 1,
		Fte:      "1",
	}, nil)
	tc.tkRepo.EXPECT().GetEmployeeTKTemplate(ctx, req.EmployeeID).Return(&tk_template_entity.TKEmployeeTemplate{
		EmployeeID:  req.EmployeeID,
		TKSettingID: employeeSetting.ID,
		TKSetting:   employeeSetting,
	}, nil)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 1, req.ProjectID).Return(&tk_template_entity.TKProjectTemplate{
		ProjectID:   req.ProjectID,
		TKTypeID:    1,
		TKSettingID: projectSetting.ID,
		TKSetting:   projectSetting,
	}, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 1).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    1,
		TKSettingID: baseSetting.ID,
		TKSetting:   baseSetting,
	}, nil)
	tc.tkRepo.EXPECT().GetWorkBalance(ctx, employeeSetting.ID, 2026).Return([]*tk_template_entity.TKSettingWorkBalance{}, nil)

	violations, err := tc.service.Check(ctx, req)
	require.NoError(t, err)

	got := groupViolationsByCode(violations)
	assert.Len(t, got[ViolationCodeShiftDuration], 15)
	for ix := range got[ViolationCodeShiftDuration] {
		assert.Equal(t, 8.0, got[ViolationCodeShiftDuration][ix].Norm)
	}
}

func TestShiftDurationRule_Check_TargetMode(t *testing.T) {
	rule := NewShiftDurationRule()
	setting := &tk_template_entity.TKSetting{ShiftDuration: new(8)}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 7), dateAt(2026, time.March, 2, 17), false),
		newShift(dateAt(2026, time.March, 3, 7), dateAt(2026, time.March, 3, 8), false),
	}
	targetShifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 3, 7), dateAt(2026, time.March, 3, 17), true),
	}

	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 7, 23), shifts, targetShifts)
	evalCtx.TargetMode = true

	violations, err := rule.Check(evalCtx)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, ViolationCodeShiftDuration, violations[0].Code)
	assert.Equal(t, 8.0, violations[0].Norm)
	assert.Equal(t, 10.0, violations[0].Violation)
	assert.Equal(t, dateAt(2026, time.March, 3, 0), violations[0].Period.Begin)
	assert.Nil(t, violations[0].Period.End)
}

func TestInterShiftRestRule_Check_EachNeighborPair(t *testing.T) {
	rule := NewInterShiftRestRule()
	setting := &tk_template_entity.TKSetting{InterShiftRest: new(11)}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 8), dateAt(2026, time.March, 2, 16), false),
		newShift(dateAt(2026, time.March, 2, 22), dateAt(2026, time.March, 2, 23), false),
		newShift(dateAt(2026, time.March, 3, 6), dateAt(2026, time.March, 3, 14), false),
	}

	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 4, 0), shifts, nil)

	violations, err := rule.Check(evalCtx)
	require.NoError(t, err)
	require.Len(t, violations, 2)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), violations[0].Period.Begin)
	require.NotNil(t, violations[0].Period.End)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), *violations[0].Period.End)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), violations[1].Period.Begin)
	require.NotNil(t, violations[1].Period.End)
	assert.Equal(t, dateAt(2026, time.March, 3, 0), *violations[1].Period.End)
}

func TestMergeAdjacentShifts_MergesTouchingIntervals(t *testing.T) {
	input := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 15), dateAt(2026, time.March, 2, 20), false),
		newShift(dateAt(2026, time.March, 2, 10), dateAt(2026, time.March, 2, 15), true),
		newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
	}

	merged := mergeAdjacentShifts(input)
	require.Len(t, merged, 2)

	assert.Equal(t, dateAt(2026, time.March, 2, 10), merged[0].BeginAt)
	assert.Equal(t, dateAt(2026, time.March, 2, 20), merged[0].EndAt)
	assert.Equal(t, dateAt(2026, time.March, 2, 0), merged[0].Day)
	assert.True(t, merged[0].IsTarget)

	assert.Equal(t, dateAt(2026, time.March, 3, 8), merged[1].BeginAt)
	assert.Equal(t, dateAt(2026, time.March, 3, 16), merged[1].EndAt)
}

func TestRules_Check_AdjacentShiftsAreCountedAsSingleShift(t *testing.T) {
	setting := &tk_template_entity.TKSetting{
		ShiftDuration:  new(8),
		InterShiftRest: new(8),
	}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 10), dateAt(2026, time.March, 2, 15), false),
		newShift(dateAt(2026, time.March, 2, 15), dateAt(2026, time.March, 2, 20), false),
	}
	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 2, 23), shifts, nil)

	shiftDurationViolations, err := NewShiftDurationRule().Check(evalCtx)
	require.NoError(t, err)
	require.Len(t, shiftDurationViolations, 1)
	assert.Equal(t, ViolationCodeShiftDuration, shiftDurationViolations[0].Code)
	assert.Equal(t, 8.0, shiftDurationViolations[0].Norm)
	assert.Equal(t, 10.0, shiftDurationViolations[0].Violation)

	interShiftViolations, err := NewInterShiftRestRule().Check(evalCtx)
	require.NoError(t, err)
	assert.Empty(t, interShiftViolations)
}

func TestContinuousRestRule_Check_HasAtLeastOneLongRestInWeek(t *testing.T) {
	rule := NewContinuousRestRule()
	setting := &tk_template_entity.TKSetting{ContinuousRest: new(42)}
	shifts := []*WorkShift{
		newShift(dateAt(2026, time.March, 2, 8), dateAt(2026, time.March, 2, 16), false),
		newShift(dateAt(2026, time.March, 3, 8), dateAt(2026, time.March, 3, 16), false),
		newShift(dateAt(2026, time.March, 6, 8), dateAt(2026, time.March, 6, 16), false),
	}

	evalCtx := evalCtxForRules(setting, dateAt(2026, time.March, 2, 0), dateAt(2026, time.March, 9, 0), shifts, nil)

	violations, err := rule.Check(evalCtx)
	require.NoError(t, err)
	assert.Empty(t, violations)
}

func TestMonthBalanceRule_Check_ProductionRateBounds(t *testing.T) {
	rule := NewMonthBalanceRule()
	setting := &tk_template_entity.TKSetting{}
	periodFrom := dateAt(2026, time.March, 1, 0)
	periodTo := dateAt(2026, time.March, 31, 0)

	t.Run("over_limit", func(t *testing.T) {
		shifts := []*WorkShift{
			newShift(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 6, 1), false), // 121h
		}
		evalCtx := evalCtxForRules(setting, periodFrom, periodTo, shifts, nil)
		evalCtx.ProductionRate = 100
		evalCtx.MonthBalanceLimits = map[string]*tk_template_entity.TKSettingWorkBalance{
			monthKey(2026, int(time.March)): {
				Year:       2026,
				Month:      int(time.March),
				OverHours:  new(20),
				UnderHours: new(20),
			},
		}

		violations, err := rule.Check(evalCtx)
		require.NoError(t, err)
		require.Len(t, violations, 1)
		assert.Equal(t, ViolationCodeOverHoursMonth, violations[0].Code)
		assert.Equal(t, 20.0, violations[0].Norm)
		assert.Equal(t, 121.0, violations[0].Violation)
	})

	t.Run("under_limit", func(t *testing.T) {
		shifts := []*WorkShift{
			newShift(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 4, 7), false), // 79h
		}
		evalCtx := evalCtxForRules(setting, periodFrom, periodTo, shifts, nil)
		evalCtx.ProductionRate = 100
		evalCtx.MonthBalanceLimits = map[string]*tk_template_entity.TKSettingWorkBalance{
			monthKey(2026, int(time.March)): {
				Year:       2026,
				Month:      int(time.March),
				OverHours:  new(20),
				UnderHours: new(20),
			},
		}

		violations, err := rule.Check(evalCtx)
		require.NoError(t, err)
		require.Len(t, violations, 1)
		assert.Equal(t, ViolationCodeUnderHoursMonth, violations[0].Code)
		assert.Equal(t, 20.0, violations[0].Norm)
		assert.Equal(t, 79.0, violations[0].Violation)
	})
}

func TestCalcProductionRate(t *testing.T) {
	assert.Equal(t, 76.0, calcProductionRate(101, 0.75))
	assert.Equal(t, 0.0, calcProductionRate(0, 1))
	assert.Equal(t, 0.0, calcProductionRate(100, 0))
}

func TestTKTemplateService_CheckBatch_Success(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	setting := &tk_template_entity.TKSetting{
		ID:             500,
		ShiftDuration:  new(8),
		InterShiftRest: new(15),
		HoursPerWeek:   new(40),
		ContinuousRest: new(40),
	}
	workBalance := []*tk_template_entity.TKSettingWorkBalance{
		{
			TKSettingID: setting.ID,
			Year:        2026,
			Month:       int(time.March),
			OverHours:   new(30),
			UnderHours:  new(30),
		},
	}

	emp1ID := 10
	emp2ID := 20
	projectID := 99

	req1 := NewCheckRequest(emp1ID, projectID, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	req2 := NewCheckRequest(emp2ID, projectID, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	items := []*CheckBatchItem{
		{
			Request: req1,
			Employee: &employee_entity.Employee{
				ID:       emp1ID,
				TKTypeID: 1,
				Fte:      "1",
			},
		},
		{
			Request: req2,
			Employee: &employee_entity.Employee{
				ID:       emp2ID,
				TKTypeID: 1, // Тот же TKTypeID, чтобы проверить кэширование
				Fte:      "1",
			},
		},
	}

	// 1. Пакетная загрузка персональных шаблонов для обоих сотрудников за 1 запрос
	tc.tkRepo.EXPECT().GetEmployeeTKTemplates(ctx, []int{emp1ID, emp2ID}).Return(map[int]*tk_template_entity.TKEmployeeTemplate{}, nil)

	// 2. Проектный и базовый шаблоны запрашиваются РОВНО ПО 1 РАЗУ (на втором сотруднике берется из кэша!)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 1, projectID).Times(1).Return(nil, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 1).Times(1).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    1,
		TKSettingID: setting.ID,
		TKSetting:   setting,
	}, nil)

	// 3. Баланс выработки также запрашивается РОВНО 1 РАЗ на весь батч
	tc.tkRepo.EXPECT().GetWorkBalance(ctx, setting.ID, 2026).Times(1).Return(workBalance, nil)

	// Вызываем батч-проверку
	result, err := tc.service.CheckBatch(ctx, items)
	require.NoError(t, err)
	require.Len(t, result, 2)

	// Проверяем, что нарушения найдены для обоих сотрудников
	require.Contains(t, result, emp1ID)
	require.Contains(t, result, emp2ID)

	got1 := groupViolationsByCode(result[emp1ID])
	assert.Len(t, got1[ViolationCodeShiftDuration], 15)
	assert.Len(t, got1[ViolationCodeHoursPerWeek], 2)
	assert.Len(t, got1[ViolationCodeOverHoursMonth], 1)

	got2 := groupViolationsByCode(result[emp2ID])
	assert.Len(t, got2[ViolationCodeShiftDuration], 15)
}

func TestTKTemplateService_CheckBatch_FallbackEmployeeFetch(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	setting := &tk_template_entity.TKSetting{
		ID:            500,
		ShiftDuration: new(8),
	}

	empID := 10
	projectID := 99

	req := NewCheckRequest(empID, projectID, false).
		WithProjectRate(100).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	// Передаем объект с TKTypeID = 0 (как было в вашем отчете)
	items := []*CheckBatchItem{
		{
			Request: req,
			Employee: &employee_entity.Employee{
				ID:       empID,
				TKTypeID: 0, // Не заполнено!
			},
		},
	}

	// Ожидаем, что сервис вызовет employeeRepo.Get для догрузки данных
	tc.employeeRepo.EXPECT().Get(ctx, empID).Return(employee_entity.Employee{
		ID:       empID,
		TKTypeID: 2, // Догрузился настоящий тип
		Fte:      "1",
	}, nil)

	tc.tkRepo.EXPECT().GetEmployeeTKTemplates(ctx, []int{empID}).Return(map[int]*tk_template_entity.TKEmployeeTemplate{}, nil)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 2, projectID).Return(nil, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 2).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    2,
		TKSettingID: setting.ID,
		TKSetting:   setting,
	}, nil)
	tc.tkRepo.EXPECT().GetWorkBalance(ctx, setting.ID, 2026).Return([]*tk_template_entity.TKSettingWorkBalance{}, nil)

	result, err := tc.service.CheckBatch(ctx, items)
	require.NoError(t, err)
	require.Contains(t, result, empID)
}

func TestTKTemplateService_CheckBatch_SkipNoTKTypeAndEmpty(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	// Пустой батч
	resEmpty, err := tc.service.CheckBatch(ctx, []*CheckBatchItem{})
	require.NoError(t, err)
	assert.Empty(t, resEmpty)

	// Сотрудник, у которого и в базе нет ТК-типа
	empID := 15
	req := NewCheckRequest(empID, 99, false).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0))

	items := []*CheckBatchItem{
		{
			Request: req,
			Employee: &employee_entity.Employee{
				ID:       empID,
				TKTypeID: 0,
			},
		},
	}

	// Сервис попытался догрузить, но в БД тоже TKTypeID = 0
	tc.employeeRepo.EXPECT().Get(ctx, empID).Return(employee_entity.Employee{
		ID:       empID,
		TKTypeID: 0,
	}, nil)
	tc.tkRepo.EXPECT().GetEmployeeTKTemplates(ctx, []int{}).Return(map[int]*tk_template_entity.TKEmployeeTemplate{}, nil)

	result, err := tc.service.CheckBatch(ctx, items)
	require.NoError(t, err)
	assert.Empty(t, result) // Сотрудник безопасно пропущен
}

func TestTKTemplateService_CheckBatchPetition_Success(t *testing.T) {
	ctx := context.Background()
	tc := newTestTKTemplateService(t)

	setting := &tk_template_entity.TKSetting{
		ID:             800,
		ShiftDuration:  new(8),
		InterShiftRest: new(15),
		HoursPerWeek:   new(40), // Это правило НЕ должно запускаться
	}

	empID := 30
	projectID := 100

	// Создаем две разные заявки для одного и того же сотрудника
	req1 := NewCheckRequest(empID, projectID, false).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	req2 := NewCheckRequest(empID, projectID, false).
		WithPeriod(dateAt(2026, time.March, 1, 0), dateAt(2026, time.March, 31, 0)).
		WithShifts(referenceMarch2026Shifts())

	emp := &employee_entity.Employee{
		ID:       empID,
		TKTypeID: 1,
		Fte:      "1",
	}

	items := []*CheckBatchItem{
		{Request: req1, Employee: emp},
		{Request: req2, Employee: emp},
	}

	tc.tkRepo.EXPECT().GetEmployeeTKTemplates(ctx, []int{empID, empID}).Return(map[int]*tk_template_entity.TKEmployeeTemplate{}, nil)
	tc.tkRepo.EXPECT().GetProjectTKTemplate(ctx, 1, projectID).Times(1).Return(nil, nil)
	tc.tkRepo.EXPECT().GetTKTemplate(ctx, 1).Times(1).Return(&tk_template_entity.TKTemplate{
		TKTypeID:    1,
		TKSettingID: setting.ID,
		TKSetting:   setting,
	}, nil)

	// ВАЖНО: tc.tkRepo.EXPECT().GetWorkBalance(...) ЗДЕСЬ НЕТ!
	// Мы проверяем, что лишний поход в базу за балансом часов не происходит!

	results, err := tc.service.CheckBatchPetition(ctx, items)
	require.NoError(t, err)
	require.Len(t, results, 2)

	// Проверяем, что результаты строго соответствуют индексам переданных заявок
	assert.Equal(t, 0, results[0].Index)
	assert.Equal(t, 1, results[1].Index)

	// Проверяем, что сработали ТОЛЬКО правила заявки (ShiftDuration), а HoursPerWeek не проверялся
	got0 := groupViolationsByCode(results[0].Violations)
	assert.Len(t, got0[ViolationCodeShiftDuration], 15)
	assert.Len(t, got0[ViolationCodeHoursPerWeek], 0)
}

type testTKTemplateService struct {
	service      *TKTemplateService
	tkRepo       *tk_template_mocks.MockITKTemplateRepository
	employeeRepo *tk_template_mocks.MockIEmployeeRepository
}

func newTestTKTemplateService(t *testing.T) *testTKTemplateService {
	t.Helper()

	ctrl := gomock.NewController(t)
	tkRepo := tk_template_mocks.NewMockITKTemplateRepository(ctrl)
	employeeRepo := tk_template_mocks.NewMockIEmployeeRepository(ctrl)

	return &testTKTemplateService{
		service:      NewTKTemplateService(tkRepo, employeeRepo),
		tkRepo:       tkRepo,
		employeeRepo: employeeRepo,
	}
}

func evalCtxForRules(setting *tk_template_entity.TKSetting, periodFrom, periodTo time.Time, shifts, targetShifts []*WorkShift) *EvaluationContext {
	req := NewCheckRequest(1, 1, true).
		WithPeriod(periodFrom, periodTo).
		WithShifts(shifts).
		WithTargetShifts(targetShifts)
	req.ProjectRate = 100
	normalizedShifts := req.PrepareShiftList()

	return &EvaluationContext{
		Request:            req,
		TargetMode:         len(req.TargetShifts) > 0,
		ProductionRate:     100,
		EffectiveSetting:   setting,
		Shifts:             normalizedShifts,
		Calendar:           BuildCalendarContext(req, normalizedShifts),
		MonthBalanceLimits: map[string]*tk_template_entity.TKSettingWorkBalance{},
	}
}

func referenceMarch2026Shifts() []*WorkShift {
	workingDays := map[int]struct{}{
		5: {}, 6: {}, 7: {}, 8: {}, 9: {},
		12: {}, 13: {}, 14: {}, 15: {}, 16: {},
		19: {}, 20: {}, 21: {}, 22: {}, 23: {},
	}

	shifts := make([]*WorkShift, 0, 31)
	for day := 1; day <= 31; day++ {
		currentDay := dateAt(2026, time.March, day, 0)
		shift := &WorkShift{Day: currentDay}
		if _, ok := workingDays[day]; ok {
			shift.BeginAt = dateAt(2026, time.March, day, 7)
			shift.EndAt = dateAt(2026, time.March, day, 16)
		}
		shifts = append(shifts, shift)
	}

	return shifts
}

func groupViolationsByCode(violations []*Violation) map[string][]*Violation {
	items := make(map[string][]*Violation)
	for ix := range violations {
		items[violations[ix].Code] = append(items[violations[ix].Code], violations[ix])
	}
	return items
}

func newShift(beginAt, endAt time.Time, isTarget bool) *WorkShift {
	return &WorkShift{
		Day:      dateAt(beginAt.Year(), beginAt.Month(), beginAt.Day(), 0),
		BeginAt:  beginAt,
		EndAt:    endAt,
		IsTarget: isTarget,
	}
}

func dateAt(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC)
}
