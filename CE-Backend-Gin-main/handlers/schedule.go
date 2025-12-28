package handlers

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"

	"saas-backend-gin/models"
	"saas-backend-gin/services"
	"saas-backend-gin/utils"
)

type ScheduleHandler struct {
	scheduleService *services.ScheduleService
}

func NewScheduleHandler() *ScheduleHandler {
	return &ScheduleHandler{
		scheduleService: services.GetScheduleService(),
	}
}

// CreateSchedule 创建日程
// @Summary 创建日程
// @Description 创建新日程
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param schedule body services.ScheduleRequest true "日程信息"
// @Success 201 {object} models.Schedule
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /schedules [post]
func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req services.ScheduleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 验证必填字段
	if req.Title == nil || *req.Title == "" {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "title 不能为空")
		utils.ErrorFrom(c, errResp)
		return
	}

	if req.StartTime == nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "startTime 不能为空")
		utils.ErrorFrom(c, errResp)
		return
	}

	// 调用 service 创建日程
	args, _ := json.Marshal(req)
	result, err := h.scheduleService.CreateSchedule(string(args), userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建日程失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.Created(c, gin.H{"message": result})
}

// GetSchedules 获取用户日程列表
// @Summary 获取日程列表
// @Description 获取当前用户的日程列表
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} models.Schedule
// @Router /schedules [get]
func (h *ScheduleHandler) GetSchedules(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var params struct {
		StartTime *string `json:"startTime"`
		EndTime   *string `json:"endTime"`
		Title     *string `json:"title"`
		Status    *string `json:"status"`
		Limit     *int    `json:"limit"`
	}

	if v := c.Query("startTime"); v != "" {
		params.StartTime = &v
	}
	if v := c.Query("endTime"); v != "" {
		params.EndTime = &v
	}
	if v := c.Query("title"); v != "" {
		params.Title = &v
	}
	if v := c.Query("status"); v != "" {
		params.Status = &v
	}
	if v := c.Query("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			params.Limit = &parsed
		}
	}

	args, _ := json.Marshal(params)
	result, err := h.scheduleService.GetSchedules(string(args), userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取日程列表失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var schedules []models.Schedule
	if err := json.Unmarshal([]byte(result), &schedules); err != nil {
		utils.OK(c, gin.H{"data": result})
		return
	}

	utils.OK(c, schedules)
}

// GetScheduleCount 获取用户日程总数（按可选筛选条件）
// @Summary 获取日程总数
// @Description 获取当前用户的日程数量，可按开始/结束时间与标题筛选
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param startTime query string false "开始时间 RFC3339"
// @Param endTime query string false "结束时间 RFC3339"
// @Param title query string false "标题模糊匹配"
// @Param status query string false "状态精确匹配"
// @Success 200 {object} object
// @Router /schedules/count [get]
func (h *ScheduleHandler) GetScheduleCount(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var params struct {
		StartTime *string `json:"startTime"`
		EndTime   *string `json:"endTime"`
		Title     *string `json:"title"`
		Status    *string `json:"status"`
	}

	if v := c.Query("startTime"); v != "" {
		params.StartTime = &v
	}
	if v := c.Query("endTime"); v != "" {
		params.EndTime = &v
	}
	if v := c.Query("title"); v != "" {
		params.Title = &v
	}
	if v := c.Query("status"); v != "" {
		params.Status = &v
	}

	args, _ := json.Marshal(params)
	result, err := h.scheduleService.GetScheduleCount(string(args), userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取日程总数失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		utils.OK(c, gin.H{"data": result})
		return
	}

	utils.OK(c, resp)
}

// GetScheduleByID 获取单个日程
// @Summary 获取日程详情
// @Description 根据ID获取日程详情
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "日程ID"
// @Success 200 {object} models.Schedule
// @Failure 404 {object} object
// @Router /schedules/{id} [get]
func (h *ScheduleHandler) GetScheduleByID(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	result, err := h.scheduleService.GetScheduleDetail(id, userID.(string))
	if err != nil || result == "" {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "日程不存在或无权访问")
		utils.ErrorFrom(c, errResp)
		return
	}

	var schedule models.Schedule
	if err := json.Unmarshal([]byte(result), &schedule); err != nil {
		utils.OK(c, gin.H{"data": result})
		return
	}

	utils.OK(c, schedule)
}

// UpdateSchedule 更新日程
// @Summary 更新日程
// @Description 更新指定日程信息
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "日程ID"
// @Param schedule body services.ScheduleRequest true "更新信息"
// @Success 200 {object} models.Schedule
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Router /schedules/{id} [put]
func (h *ScheduleHandler) UpdateSchedule(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var req services.ScheduleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 设置 ID 用于 service 识别
	idStr := id
	req.ID = &idStr

	args, _ := json.Marshal(req)
	result, err := h.scheduleService.UpdateSchedule(string(args), userID.(string))
	if err != nil || result == "Schedule not found or access denied" {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, result)
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"message": result})
}

// DeleteSchedule 删除日程
// @Summary 删除日程
// @Description 删除指定日程
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "日程ID"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /schedules/{id} [delete]
func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	args := `{"id":"` + id + `"}`
	result, err := h.scheduleService.DeleteSchedule(args, userID.(string))
	if err != nil || result == "Schedule not found or access denied" {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, result)
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"message": result})
}

// GetUserReminders 获取用户的所有提醒记录
// @Summary 获取用户提醒列表
// @Description 获取当前用户的所有日程提醒记录
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param status query string false "过滤状态: pending(未提醒)/sent(已提醒)/all(全部,默认)"
// @Param limit query int false "返回数量限制(默认100)"
// @Success 200 {object} object
// @Failure 500 {object} object
// @Router /schedules/reminders [get]
func (h *ScheduleHandler) GetUserReminders(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 查询参数
	status := c.DefaultQuery("status", "all")
	limitStr := c.DefaultQuery("limit", "100")

	// 解析 limit
	limit := 100
	if limitInt, err := json.Number(limitStr).Int64(); err == nil && limitInt > 0 {
		limit = int(limitInt)
	}

	// 调用服务层
	reminders, err := h.scheduleService.GetUserReminders(userID.(string), status, limit)
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "查询提醒失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{
		"total":     len(reminders),
		"reminders": reminders,
	})
}

// DeleteRecurrenceSeries 删除重复日程系列
// @Summary 删除重复日程系列
// @Description 删除重复日程模板，可选删除相关实例
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param parentId path string true "模板ID（从实例的parentId获取）"
// @Param deleteInstances query string false "删除实例策略: none(只删模板,默认)/future(删未来实例)/all(删所有实例)"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Router /schedules/series/{parentId} [delete]
func (h *ScheduleHandler) DeleteRecurrenceSeries(c *gin.Context) {
	userID, _ := c.Get("user_id")
	parentID := c.Param("parentId")
	deleteInstances := c.DefaultQuery("deleteInstances", "none")

	// 验证参数
	if deleteInstances != "none" && deleteInstances != "future" && deleteInstances != "all" {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "deleteInstances参数无效，只能是 none, future, all")
		utils.ErrorFrom(c, errResp)
		return
	}

	// 调用服务层删除
	deletedCount, retainedCount, err := services.GetRecurrenceService().DeleteRecurrenceTemplate(parentID, deleteInstances, userID.(string))
	if err != nil {
		if err.Error() == "access denied or template not found" {
			errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "重复日程系列不存在或无权访问")
			utils.ErrorFrom(c, errResp)
			return
		}
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "删除失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{
		"message":           "Recurrence series deleted successfully",
		"templateId":        parentID,
		"deletedInstances":  deletedCount,
		"retainedInstances": retainedCount,
	})
}

// GetRecurrenceTemplates 获取用户的所有重复日程模板
// @Summary 获取重复日程模板列表
// @Description 获取当前用户创建的所有重复日程模板及统计信息
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} object
// @Failure 500 {object} object
// @Router /schedules/templates [get]
func (h *ScheduleHandler) GetRecurrenceTemplates(c *gin.Context) {
	userID, _ := c.Get("user_id")

	templates, err := services.GetRecurrenceService().GetRecurrenceTemplates(userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "查询模板失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, templates)
}

// UpdateRecurrenceSeries 更新重复日程系列（模板）
// @Summary 更新重复日程模板
// @Description 更新重复日程模板的所有配置（前端传入完整数据），不影响已生成的实例
// @Tags schedule
// @Accept json
// @Produce json
// @Security Bearer
// @Param parentId path string true "模板ID（从实例的parentId获取）"
// @Param schedule body services.ScheduleRequest true "模板完整数据"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Router /schedules/series/{parentId} [put]
func (h *ScheduleHandler) UpdateRecurrenceSeries(c *gin.Context) {
	userID, _ := c.Get("user_id")
	parentID := c.Param("parentId")

	var req services.ScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 调用服务层更新
	err := services.GetRecurrenceService().UpdateRecurrenceTemplate(parentID, req, userID.(string))
	if err != nil {
		if err.Error() == "access denied or template not found" || err.Error() == "template not found" {
			errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "重复日程模板不存在或无权访问")
			utils.ErrorFrom(c, errResp)
			return
		}
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{
		"message":    "Recurrence template updated successfully",
		"templateId": parentID,
	})
}
