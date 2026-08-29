package petition_router

import (
	"strconv"

	"github.com/gin-gonic/gin"
	petition_router_models "github.com/winterkl/shift-compliance-engine/internal/controller/http/v1/petition/models"
	"github.com/winterkl/shift-compliance-engine/internal/controller/middleware"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
	employee_entity "github.com/winterkl/shift-compliance-engine/internal/domain/employee/entity"
	petition_entity "github.com/winterkl/shift-compliance-engine/internal/domain/petition/entity"
	"github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"
)

const (
	pathParamPetitionID         = "petition_id"
	pathParamPetitionTypeID     = "type_id"
	pathParamCommentID          = "comment_id"
	pathParamDayID              = "day_id"
	pathParamParticipantID      = "participant_id"
	pathParamPlannedActivityID  = "planned_activity_id"
	pathParamPetitionEmployeeID = "employee_id"
)

var (
	privilegedRoles = []int{employee_entity.RoleAdmin, employee_entity.RolePlan, employee_entity.RoleRg, employee_entity.RoleSv}
)

type router struct {
	uc           IPetitionUseCase
	correctionUC ICorrectionScheduleUseCase
	exchangeUC   IExchangeShiftUseCase
	plannedUC    IPlannedActivityUseCase
}

func New(
	handler *gin.RouterGroup,
	uc IPetitionUseCase,
	correctionUC ICorrectionScheduleUseCase,
	exchangeUC IExchangeShiftUseCase,
	plannedUC IPlannedActivityUseCase,
) {
	r := router{
		uc:           uc,
		correctionUC: correctionUC,
		exchangeUC:   exchangeUC,
		plannedUC:    plannedUC,
	}

	h := handler.Group("/petition", middleware.CheckRole(employee_entity.AllRoles))
	{
		h.GET("/:"+pathParamPetitionID+"/permission", r.getPermission)
		h.GET("/:"+pathParamPetitionID+"/comment-presets", r.getCommentPresets)

		restricted := h.Group("", middleware.CheckRole(privilegedRoles))
		{
			restricted.GET("/select/author/:"+pathParamPetitionTypeID, r.getAuthorSelectList)
			restricted.GET("/select/performer/:"+pathParamPetitionTypeID, r.getPerformerSelectList)
		}

		s := h.Group("/create")
		{
			s.GET("", r.getInfo)
			s.POST("/change", r.createPetitionChangeSchedule)
			s.POST("/side", r.createPetitionSideSchedule)
		}

		ses := h.Group("/create-exchange")
		{
			ses.GET("", r.getExchangeShiftInfo)
			ses.GET("/exist-petition", r.getExistPetition)
			ses.POST("", r.createExchangeShift)
		}

		cm := h.Group("/:" + pathParamPetitionID + "/comment")
		{
			cm.GET("", r.getCommentList)

			cmRestricted := cm.Group("", middleware.CheckRole(privilegedRoles))
			{
				cmRestricted.PUT("/:"+pathParamCommentID, r.editComment)
				cmRestricted.DELETE("/:"+pathParamCommentID, r.deleteComment)
			}
		}

		cs := h.Group("/correction_schedule")
		{
			cs.GET("", r.getCorrectionScheduleList)
			cs.GET("/statuses/select", r.getSelectCorrectionStatusList)
			cs.GET("/types/select", r.getSelectCorrectionTypeList)
			cs.GET("/:"+pathParamPetitionID, r.getCorrectionSchedule)

			csRestricted := cs.Group("", middleware.CheckRole(privilegedRoles))
			{
				csRestricted.PUT("/:"+pathParamPetitionID+"/edit-shift", r.editShift)
				csRestricted.DELETE("/:"+pathParamPetitionID+"/schedule/:"+pathParamDayID, r.removePetitionScheduleShiftDay)
			}

			tr := cs.Group("/:" + pathParamPetitionID + "/transition")
			{
				tr.PUT("/add-watchers", r.correctionAddWatchers)
				tr.POST("/add-comment", r.correctionAddComment)
				tr.POST("/cancel", r.correctionCancel)
				tr.POST("/provide-feedback", r.correctionProvideFeedback)

				trRestricted := tr.Group("", middleware.CheckRole(privilegedRoles))
				{
					trRestricted.PUT("/edit-performer", r.correctionEditPerformer)
					trRestricted.POST("/in-progress", r.correctionInProgress)
					trRestricted.POST("/return-in-progress", r.correctionReturnInProgress)
					trRestricted.POST("/delay", r.correctionDelay)
					trRestricted.POST("/decline", r.correctionDecline)
					trRestricted.POST("/wait-feedback", r.correctionWaitFeedback)
					trRestricted.POST("/wait-boss-approve", r.correctionWaitBossApprove)
					trRestricted.POST("/boss-approve", r.correctionBossApprove)
					trRestricted.POST("/boss-decline", r.correctionBossDecline)
					trRestricted.POST("/approve", r.correctionApprove)
					trRestricted.POST("/scheduler-decline", r.correctionSchedulerDecline)
				}
			}
		}

		es := h.Group("/exchange-shift")
		{
			es.GET("", r.getExchangeShiftList)
			es.GET("/statuses/select", r.getSelectExchangeShiftStatusesList)

			pes := es.Group("/:" + pathParamPetitionID)
			{
				pes.GET("", r.getExchangeShift)
				pes.POST("/add-participate", r.participate)

				part := pes.Group("/part/:" + pathParamParticipantID)
				{
					part.PUT("/accept", r.partAccept)
					part.PUT("/cancel", r.partCancel)
					part.PUT("/refuse", r.partRefuse)
				}
			}

			tr := es.Group("/:" + pathParamPetitionID + "/transition")
			{
				tr.POST("/cancel", r.exchangeCancel)
				tr.POST("/add-comment", r.exchangeAddComment)

				trRestricted := tr.Group("", middleware.CheckRole(privilegedRoles))
				{
					trRestricted.POST("/approve", r.exchangeApprove)
					trRestricted.POST("/decline", r.exchangeDecline)
				}
			}
		}

		pa := h.Group("/planned-activity", middleware.CheckRole(privilegedRoles))
		{
			pa.GET("/statuses/select", r.getSelectPlannedStatusesList)
			pa.GET("/check-employee-scheme", r.checkPlannedEmployeeScheme)
			pa.POST("", r.createPlannedActivity)
			pa.GET("", r.getPlannedActivityList)
			pa.GET("/:"+pathParamPetitionID, r.getPlannedActivity)
			pa.DELETE("/:"+pathParamPlannedActivityID+"/:"+pathParamPetitionEmployeeID, r.deletePlannedActivity)

			tr := pa.Group("/:" + pathParamPetitionID + "/transition")
			{
				tr.POST("/add-comment", r.plannedAddComment)
				tr.PUT("/add-watchers", r.plannedAddWatchers)
				tr.PUT("/edit-performer", r.plannedEditPerformer)
				tr.POST("/cancel", r.plannedCancel)
				tr.POST("/provide-feedback", r.plannedProvideFeedback)
				tr.POST("/in-progress", r.plannedInProgress)
				tr.POST("/return-in-progress", r.plannedReturnInProgress)
				tr.POST("/delay", r.plannedDelay)
				tr.POST("/decline", r.plannedDecline)
				tr.POST("/wait-feedback", r.plannedWaitFeedback)
				tr.POST("/wait-boss-approve", r.plannedWaitBossApprove)
				tr.POST("/boss-approve", r.plannedBossApprove)
				tr.POST("/boss-decline", r.plannedBossDecline)
				tr.POST("/approve", r.plannedApprove)
				tr.POST("/scheduler-decline", r.plannedSchedulerDecline)
			}
		}
	}
}

func (r *router) getPermission(ctx *gin.Context) {
	var reqData petition_router_models.GetPermissionRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.uc.GetPermission(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getCommentPresets(ctx *gin.Context) {
	var reqData petition_router_models.GetCommentPresetsRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindQuery(&reqData)

	domainData := reqData.ToDomain()

	data, err := r.uc.GetCommentPresets(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getAuthorSelectList(ctx *gin.Context) {
	typeID, err := strconv.Atoi(ctx.Param(pathParamPetitionTypeID))
	if err != nil {
		response.SendValidError(ctx, err.Error())
		return
	}

	data, err := r.uc.GetAuthorSelectList(ctx, typeID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getPerformerSelectList(ctx *gin.Context) {
	typeID, err := strconv.Atoi(ctx.Param(pathParamPetitionTypeID))
	if err != nil {
		response.SendValidError(ctx, err.Error())
		return
	}

	data, err := r.uc.GetPerformerSelectList(ctx, typeID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getCommentList(ctx *gin.Context) {
	var reqData petition_router_models.GetCommentListRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.uc.GetCommentList(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) editComment(ctx *gin.Context) {
	var reqData petition_router_models.EditCommentRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.uc.EditComment(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) deleteComment(ctx *gin.Context) {
	var reqData petition_router_models.DeleteCommentRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.uc.DeleteComment(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getExchangeShiftList(ctx *gin.Context) {
	var reqData petition_router_models.GetExchangeShiftListRequest
	_ = ctx.ShouldBindQuery(&reqData)

	pagination, err := paginate.NewPagination(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.exchangeUC.GetExchangeShiftList(ctx, domainData, pagination)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkDataPagination(ctx, data, pagination)
}

func (r *router) getExchangeShift(ctx *gin.Context) {
	var reqData petition_router_models.GetExchangeShiftRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.exchangeUC.GetExchangeShift(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getSelectExchangeShiftStatusesList(ctx *gin.Context) {
	data, err := r.uc.SelectExchangeStatusList(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) participate(ctx *gin.Context) {
	var reqData petition_router_models.ParticipateRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainModel := reqData.ToDomain(middleware.MustGetUser(ctx))

	if err := r.exchangeUC.Participate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) partAccept(ctx *gin.Context) {
	var reqData petition_router_models.TransitionParticipateRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainModel := reqData.ToDomain(middleware.MustGetUser(ctx))

	if err := r.exchangeUC.AcceptParticipate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) partCancel(ctx *gin.Context) {
	var reqData petition_router_models.TransitionParticipateRequest
	_ = ctx.ShouldBindUri(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.exchangeUC.CancelParticipate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) partRefuse(ctx *gin.Context) {
	var reqData petition_router_models.TransitionParticipateRequest
	_ = ctx.ShouldBindUri(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.ToDomain(user)

	if err := r.exchangeUC.RefuseParticipate(ctx, domainModel); err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) exchangeCancel(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.exchangeUC.Cancel(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) exchangeAddComment(ctx *gin.Context) {
	var reqData petition_router_models.AddCommentRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.exchangeUC.AddComment(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) exchangeDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.exchangeUC.Decline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) exchangeApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.exchangeUC.Approve(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getExchangeShiftInfo(ctx *gin.Context) {
	var reqData petition_router_models.GetExchangeShiftInfoRequest
	_ = ctx.ShouldBindQuery(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.Restrict(user).ToDomain(user)

	data, err := r.exchangeUC.GetExchangeInfo(ctx, domainModel)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getExistPetition(ctx *gin.Context) {
	var reqData petition_router_models.GetExistPetitionRequest
	_ = ctx.ShouldBindQuery(&reqData)

	domainModel := reqData.Restrict(middleware.MustGetUser(ctx)).ToDomain()

	data, err := r.exchangeUC.GetExistPetition(ctx, domainModel)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) createExchangeShift(ctx *gin.Context) {
	var reqData petition_router_models.CreateExchangeShiftRequest
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)
	domainModel := reqData.Restrict(user).ToDomain(user)

	data, err := r.exchangeUC.CreateExchangeShift(ctx, domainModel)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getInfo(ctx *gin.Context) {
	var reqData petition_router_models.GetInfoCorrectScheduleRequest
	_ = ctx.ShouldBindQuery(&reqData)

	domainData := reqData.ToDomain()

	data, err := r.correctionUC.GetInfo(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) createPetitionChangeSchedule(ctx *gin.Context) {
	var reqData petition_router_models.CreateChangeScheduleRequest
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)

	domainData := reqData.Restrict(user).ToDomain(user)

	err := r.correctionUC.CreateChangeSchedule(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) createPetitionSideSchedule(ctx *gin.Context) {
	var reqData petition_router_models.CreateSideScheduleRequest
	_ = ctx.ShouldBindJSON(&reqData)

	user := middleware.MustGetUser(ctx)

	domainData := reqData.Restrict(user).ToDomain(user)

	err := r.correctionUC.CreateSideSchedule(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getCorrectionScheduleList(ctx *gin.Context) {
	var reqData petition_router_models.GetCorrectionScheduleListRequest
	_ = ctx.ShouldBindQuery(&reqData)

	pagination, err := paginate.NewPagination(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.correctionUC.GetCorrectionScheduleList(ctx, domainData, pagination)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkDataPagination(ctx, data, pagination)
}

func (r *router) getSelectCorrectionStatusList(ctx *gin.Context) {
	data, err := r.uc.SelectCorrectionStatusList(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getSelectCorrectionTypeList(ctx *gin.Context) {
	response.SendOkData(ctx, petition_entity.MpCorrectionType.ToSelectItems())
}

func (r *router) getCorrectionSchedule(ctx *gin.Context) {
	var reqData petition_router_models.GetCorrectionScheduleRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.correctionUC.GetCorrectionSchedule(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) editShift(ctx *gin.Context) {
	var reqData petition_router_models.EditShiftRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.EditShift(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) removePetitionScheduleShiftDay(ctx *gin.Context) {
	var reqData petition_router_models.RemovePetitionScheduleShiftDayRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.uc.RemovePetitionScheduleShiftDay(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionAddComment(ctx *gin.Context) {
	var reqData petition_router_models.AddCommentRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.AddComment(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionAddWatchers(ctx *gin.Context) {
	var reqData petition_router_models.AddWatchersRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.AddWatchers(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionCancel(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.Cancel(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionProvideFeedback(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.ProvideFeedback(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionEditPerformer(ctx *gin.Context) {
	var reqData petition_router_models.EditPerformerRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.EditPerformer(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionInProgress(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.InProgress(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionReturnInProgress(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.ReturnInProgress(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionDelay(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.Delay(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.Decline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionWaitFeedback(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.WaitFeedback(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionWaitBossApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.WaitBossApprove(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionBossApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.BossApprove(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionBossDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.BossDecline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.Approve(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) correctionSchedulerDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.correctionUC.SchedulerDecline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) checkPlannedEmployeeScheme(ctx *gin.Context) {
	var reqData petition_router_models.CheckEmployeeSchemeRequest
	_ = ctx.ShouldBindQuery(&reqData)

	data, err := r.plannedUC.CheckEmployeeScheme(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) createPlannedActivity(ctx *gin.Context) {
	var reqData petition_router_models.CreatePlannedActivityRequest
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.plannedUC.CreatePlannedActivity(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) getPlannedActivityList(ctx *gin.Context) {
	var reqData petition_router_models.GetPlannedActivityListRequest
	_ = ctx.ShouldBindQuery(&reqData)

	pagination, err := paginate.NewPagination(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.plannedUC.GetPlannedActivityList(ctx, domainData, pagination)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkDataPagination(ctx, data, pagination)
}

func (r *router) getPlannedActivity(ctx *gin.Context) {
	var reqData petition_router_models.GetPlannedActivityRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	data, err := r.plannedUC.GetPlannedActivity(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) deletePlannedActivity(ctx *gin.Context) {
	var reqData petition_router_models.DeletePlannedActivityRequest
	_ = ctx.ShouldBindUri(&reqData)

	err := r.plannedUC.DeletePlannedActivity(ctx, reqData.ToDomain())
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedAddComment(ctx *gin.Context) {
	var reqData petition_router_models.AddCommentRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.AddComment(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedAddWatchers(ctx *gin.Context) {
	var reqData petition_router_models.AddWatchersRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.AddWatchers(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedEditPerformer(ctx *gin.Context) {
	var reqData petition_router_models.EditPerformerRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.EditPerformer(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedCancel(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.Cancel(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedProvideFeedback(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.ProvideFeedback(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedInProgress(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.InProgress(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedReturnInProgress(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.ReturnInProgress(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedDelay(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.Delay(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.Decline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedWaitFeedback(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.WaitFeedback(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedWaitBossApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.WaitBossApprove(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedBossApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.BossApprove(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedBossDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.BossDecline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedApprove(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.Approve(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) plannedSchedulerDecline(ctx *gin.Context) {
	var reqData petition_router_models.TransitionRequest

	_ = ctx.ShouldBindUri(&reqData)
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain(middleware.MustGetUser(ctx))

	err := r.plannedUC.SchedulerDecline(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOk(ctx)
}

func (r *router) getSelectPlannedStatusesList(ctx *gin.Context) {
	data, err := r.uc.SelectPlannedStatusList(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}
