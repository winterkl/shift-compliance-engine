package tk_template_router

import (
	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/tk_template/models/dto"
	"github.com/winterkl/shift-compliance-engine/internal/controller/middleware"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

const (
	pathParamTKTypeID   = "tk_type_id"
	pathParamProjectID  = "project_id"
	pathParamEmployeeID = "employee_id"
)

type router struct {
	uc ITKTemplateUC
}

func New(handler *gin.RouterGroup, uc ITKTemplateUC) {

	r := router{
		uc: uc,
	}

	selector := handler.Group("/select")
	{
		// Для копирования настроек ТК у другого оператора
		selector.GET("/tk-template/employees", r.getSelectEmployeeTKTemplate)

		// Для копирования настроек ТК с другого проекта
		selector.GET("/tk-template/projects/:"+pathParamTKTypeID, r.getSelectProjectTKTemplate)

		selector.GET("/tk-template/type", r.selectTKType)
	}

	h := handler.Group("/tk-template", middleware.CheckRole(employee_entity.ManagementTeamRoles))
	{
		h.POST("", r.createTKTemplate)
		h.PUT("/:"+pathParamTKTypeID, r.updateTKTemplate)
		h.GET("/:"+pathParamTKTypeID, r.getTKTemplate)
		h.GET("/type", r.getTKTypeList)
		h.DELETE("/:"+pathParamTKTypeID, r.deleteTKTemplate)

		workBalance := h.Group("/:" + pathParamTKTypeID + "/work-balance")
		{
			workBalance.POST("", r.saveTKWorkBalance)
			workBalance.GET("", r.getTKWorkBalance)
		}

		// Шаблоны ТК проектов
		projects := h.Group("/projects")
		{
			projectTKTemplate := projects.Group("/:"+pathParamProjectID, middleware.CheckRole(employee_entity.ManagementTeamRoles))
			{
				// Сохранить шаблон
				projectTKTemplate.POST("", r.saveProjectTKTemplate)
				// Получить шаблон
				projectTKTemplate.GET("/:"+pathParamTKTypeID, r.getProjectTKTemplate)

				// Переработка/Недоработка
				projectWB := projectTKTemplate.Group("/:" + pathParamTKTypeID + "/work-balance")
				{
					// Получить Переработка/Недоработка
					projectWB.GET("", r.getProjectTKWorkBalance)
					// Сохранить Переработка/Недоработка
					projectWB.POST("", r.saveProjectTKWorkBalance)
				}
			}
		}

		// Шаблоны ТК операторов
		employee := h.Group("/employees", middleware.CheckRole(employee_entity.ManagementTeamRoles))
		{
			employeeTKTemplate := employee.Group("/:"+pathParamEmployeeID,
				middleware.CheckRole(append(employee_entity.ManagementTeamRoles, employee_entity.RoleOp)))
			{
				// Сохранить шаблон
				employeeTKTemplate.POST("", r.saveEmployeeTKTemplate)
				// Получить шаблон
				employeeTKTemplate.GET("/:"+pathParamTKTypeID, r.getEmployeeTKTemplate)
				// Получить заданный у оператора индивидуальный шаблон
				employeeTKTemplate.GET("", r.getEmployeeActualTKTemplate)

				// Переработка/Недоработка
				employeeWB := employeeTKTemplate.Group("/:" + pathParamTKTypeID + "/work-balance")
				{
					// Получить Переработка/Недоработка
					employeeWB.GET("", r.getEmployeeTKWorkBalance)
					// Сохранить Переработка/Недоработка
					employeeWB.POST("", r.saveEmployeeTKWorkBalance)
				}
			}
		}
	}

}

// Шаблоны ТК
func (r *router) createTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.CreateTKTemplateRequest
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	data, err := r.uc.CreateTKTemplate(ctx, domainModel)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) updateTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.UpdateTKTemplateRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.UpdateTKTemplate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) selectTKType(ctx *gin.Context) {

	data, err := r.uc.SelectTypeList(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getTKTypeList(ctx *gin.Context) {

	pagination, err := paginate.NewPagination(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	data, err := r.uc.GetTKTypeList(ctx, pagination)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkDataPagination(ctx, data, pagination)
}

func (r *router) getTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetTKTemplateRequest
	_ = ctx.ShouldBindUri(&reqData)

	data, err := r.uc.GetTKTemplate(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindQuery(&reqData)

	data, err := r.uc.GetWorkBalance(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) saveTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.SaveTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.SaveWorkBalance(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) deleteTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.DeleteTKTemplateRequest
	_ = ctx.ShouldBindUri(&reqData)

	if err := r.uc.DeleteTKTemplate(ctx, reqData.ToDomain()); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

// Шаблоны ТК операторов
func (r *router) saveEmployeeTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.SaveEmployeeTKTemplateRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.SaveEmployeeTKTemplate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getEmployeeTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetEmployeeTKTemplateRequest
	_ = ctx.ShouldBindUri(&reqData)

	data, err := r.uc.GetEmployeeTKTemplate(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getEmployeeActualTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetEmployeeActualTKTemplateRequest
	_ = ctx.ShouldBindUri(&reqData)

	data, err := r.uc.GetEmployeeActualTKTemplate(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getEmployeeTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetEmployeeTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindQuery(&reqData)

	data, err := r.uc.GetEmployeeWorkBalance(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) saveEmployeeTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.SaveEmployeeTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.SaveEmployeeWorkBalance(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getSelectEmployeeTKTemplate(ctx *gin.Context) {

	list, err := r.uc.GetSelectEmployeeTKTemplate(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, list)
}

// Шаблоны ТК проектов

func (r *router) saveProjectTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.SaveProjectTKTemplateRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.SaveProjectTKTemplate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}
	response.SendOk(ctx)
}

func (r *router) getProjectTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetProjectTKTemplateRequest
	_ = ctx.ShouldBindUri(&reqData)

	data, err := r.uc.GetProjectTKTemplate(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}
	response.SendOkData(ctx, data)
}

func (r *router) getProjectTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetProjectTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindQuery(&reqData)

	data, err := r.uc.GetProjectWorkBalance(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) saveProjectTKWorkBalance(ctx *gin.Context) {

	var reqData tk_template_router_dto.SaveProjectTKTemplateWorkBalanceRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.uc.SaveProjectWorkBalance(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getSelectProjectTKTemplate(ctx *gin.Context) {

	var reqData tk_template_router_dto.GetSelectProjectTKTemplate
	_ = ctx.ShouldBindUri(&reqData)

	list, err := r.uc.GetSelectProjectTKTemplate(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, list)
}
