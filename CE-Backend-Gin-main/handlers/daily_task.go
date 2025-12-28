package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"github.com/gin-gonic/gin"

	"saas-backend-gin/services"
	"saas-backend-gin/utils"
)

type DailyTaskHandler struct {
	dailyTaskService *services.DailyTaskService
}

func NewDailyTaskHandler() *DailyTaskHandler {
	return &DailyTaskHandler{
		dailyTaskService: services.GetDailyTaskService(),
	}
}

// CreateDailyTask 创建日常任务
// @Summary 创建日常任务
// @Description 创建新的日常任务
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param task body services.DailyTaskRequest true "日常任务信息"
// @Success 201 {object} map[string]interface{}
// @Router /daily-tasks [post]
func (h *DailyTaskHandler) CreateDailyTask(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req services.DailyTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	args, _ := json.Marshal(req)
	result, err := h.dailyTaskService.CreateDailyTask(string(args), userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建日常任务失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var task map[string]interface{}
	json.Unmarshal([]byte(result), &task)
	utils.Created(c, task)
}

// GetDailyTasks 获取日常任务列表
// @Summary 获取日常任务列表
// @Description 获取当前用户的日常任务列表
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param status query string false "任务状态（active/paused）"
// @Success 200 {array} map[string]interface{}
// @Router /daily-tasks [get]
func (h *DailyTaskHandler) GetDailyTasks(c *gin.Context) {
	userID, _ := c.Get("user_id")
	status := c.Query("status")

	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	result, err := h.dailyTaskService.GetDailyTasks(userID.(string), statusPtr)
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取日常任务失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var tasks []map[string]interface{}
	json.Unmarshal([]byte(result), &tasks)
	utils.OK(c, tasks)
}

// GetDailyTaskDetail 获取单个日常任务详情
// @Summary 获取日常任务详情
// @Description 根据ID获取日常任务详情
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id [get]
func (h *DailyTaskHandler) GetDailyTaskDetail(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	result, err := h.dailyTaskService.GetDailyTaskDetail(taskID, userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "任务不存在", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var task map[string]interface{}
	json.Unmarshal([]byte(result), &task)
	utils.OK(c, task)
}

// UpdateDailyTask 更新日常任务
// @Summary 更新日常任务
// @Description 更新日常任务信息
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Param task body services.DailyTaskRequest true "更新信息"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id [put]
func (h *DailyTaskHandler) UpdateDailyTask(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")
	var req services.DailyTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	args, _ := json.Marshal(req)
	result, err := h.dailyTaskService.UpdateDailyTask(taskID, string(args), userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新日常任务失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var task map[string]interface{}
	json.Unmarshal([]byte(result), &task)
	utils.OK(c, task)
}

// UpdateDailyTaskStatus 更新日常任务状态
// @Summary 更新日常任务状态
// @Description 激活或暂停日常任务
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Param status body map[string]string true "状态（active/paused）"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id/status [patch]
func (h *DailyTaskHandler) UpdateDailyTaskStatus(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	status, ok := req["status"]
	if !ok || status == "" {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "status 不能为空")
		utils.ErrorFrom(c, errResp)
		return
	}

	result, err := h.dailyTaskService.UpdateDailyTaskStatus(taskID, status, userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新状态失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var task map[string]interface{}
	json.Unmarshal([]byte(result), &task)
	utils.OK(c, task)
}

// DeleteDailyTask 删除日常任务
// @Summary 删除日常任务
// @Description 删除日常任务
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id [delete]
func (h *DailyTaskHandler) DeleteDailyTask(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	result, err := h.dailyTaskService.DeleteDailyTask(taskID, userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "删除日常任务失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"message": result})
}

// LogCompletion 记录打卡
// @Summary 打卡
// @Description 标记今天是否完成该日常任务
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Param log body map[string]interface{} true "打卡信息（completed: bool, note?: string）"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id/log [post]
func (h *DailyTaskHandler) LogCompletion(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	completed, ok := req["completed"].(bool)
	if !ok {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "completed 必须是布尔值")
		utils.ErrorFrom(c, errResp)
		return
	}

	var note *string
	if n, ok := req["note"].(string); ok && n != "" {
		note = &n
	}

	result, err := h.dailyTaskService.LogCompletion(taskID, userID.(string), completed, note)
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "打卡失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var log map[string]interface{}
	json.Unmarshal([]byte(result), &log)
	utils.OK(c, log)
}

// CancelTodayLog 取消今日打卡（软删除）
// @Summary 取消今日打卡
// @Description 软删除今天的打卡记录
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id/log/today [delete]
func (h *DailyTaskHandler) CancelTodayLog(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	msg, err := h.dailyTaskService.CancelTodayLog(taskID, userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "取消今日打卡失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"message": msg})
}

// GetLogs 获取打卡记录
// @Summary 获取打卡记录
// @Description 获取日常任务的历史打卡记录
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Param days query int false "过去多少天的记录（默认30）"
// @Success 200 {array} map[string]interface{}
// @Router /daily-tasks/:id/logs [get]
func (h *DailyTaskHandler) GetLogs(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	days := 30
	if d := c.Query("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 {
			days = parsed
		}
	}

	result, err := h.dailyTaskService.GetLogs(taskID, userID.(string), days)
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取打卡记录失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var logs []map[string]interface{}
	json.Unmarshal([]byte(result), &logs)
	utils.OK(c, logs)
}

// GetStats 获取统计信息
// @Summary 获取统计信息
// @Description 获取日常任务的完成率和连续打卡数等统计
// @Tags daily-task
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /daily-tasks/:id/stats [get]
func (h *DailyTaskHandler) GetStats(c *gin.Context) {
	userID, _ := c.Get("user_id")
	taskID := c.Param("id")

	result, err := h.dailyTaskService.GetStats(taskID, userID.(string))
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取统计失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	var stats map[string]interface{}
	json.Unmarshal([]byte(result), &stats)
	utils.OK(c, stats)
}
