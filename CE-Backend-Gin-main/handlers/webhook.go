package handlers

import (
	"github.com/gin-gonic/gin"

	"saas-backend-gin/services"
	"saas-backend-gin/utils"
)

type WebhookHandler struct{}

func NewWebhookHandler() *WebhookHandler {
	return &WebhookHandler{}
}

// CreateWebhookConfig 创建Webhook配置
// @Summary 创建Webhook配置
// @Description 创建新的Webhook配置
// @Tags webhook
// @Accept json
// @Produce json
// @Security Bearer
// @Param config body object true "Webhook配置"
// @Success 201 {object} models.WebhookConfig
// @Failure 400 {object} object
// @Router /webhooks [post]
func (h *WebhookHandler) CreateWebhookConfig(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req struct {
		Platform   string  `json:"platform" binding:"required"`
		WebhookUrl string  `json:"webhookUrl" binding:"required"`
		Name       *string `json:"name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetWebhookService()
	config, err := svc.CreateWebhookConfig(userID.(string), services.CreateWebhookConfigRequest{
		Platform:   req.Platform,
		WebhookUrl: req.WebhookUrl,
		Name:       req.Name,
	})

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建Webhook配置失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.Created(c, config)
}

// GetWebhookConfigs 获取Webhook配置列表
// @Summary 获取Webhook配置
// @Description 获取当前用户的Webhook配置列表
// @Tags webhook
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} models.WebhookConfig
// @Router /webhooks [get]
func (h *WebhookHandler) GetWebhookConfigs(c *gin.Context) {
	userID, _ := c.Get("user_id")

	svc := services.GetWebhookService()
	configs, err := svc.GetWebhookConfigs(userID.(string))

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取Webhook配置列表失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, configs)
}

// UpdateWebhookConfig 更新Webhook配置
// @Summary 更新Webhook配置
// @Description 更新指定Webhook配置
// @Tags webhook
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "配置ID"
// @Param config body object true "更新信息"
// @Success 200 {object} models.WebhookConfig
// @Failure 404 {object} object
// @Router /webhooks/{id} [put]
func (h *WebhookHandler) UpdateWebhookConfig(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var req struct {
		Platform            *string `json:"platform"`
		WebhookUrl          *string `json:"webhookUrl"`
		Name                *string `json:"name"`
		IsActive            *bool   `json:"isActive"`
		NotifyOnCreate      *bool   `json:"notifyOnCreate"`
		NotifyOnUpdate      *bool   `json:"notifyOnUpdate"`
		NotifyOnCancel      *bool   `json:"notifyOnCancel"`
		NotifyOnReminder    *bool   `json:"notifyOnReminder"`
		NotifyDailySummary  *bool   `json:"notifyDailySummary"`
		NotifyWeeklySummary *bool   `json:"notifyWeeklySummary"`
		NotifyOnConflict    *bool   `json:"notifyOnConflict"`
		ReminderMinutes     *int    `json:"reminderMinutes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetWebhookService()
	config, err := svc.UpdateWebhookConfig(id, userID.(string), services.UpdateWebhookConfigRequest{
		Platform:            req.Platform,
		WebhookUrl:          req.WebhookUrl,
		Name:                req.Name,
		IsActive:            req.IsActive,
		NotifyOnCreate:      req.NotifyOnCreate,
		NotifyOnUpdate:      req.NotifyOnUpdate,
		NotifyOnCancel:      req.NotifyOnCancel,
		NotifyOnReminder:    req.NotifyOnReminder,
		NotifyDailySummary:  req.NotifyDailySummary,
		NotifyWeeklySummary: req.NotifyWeeklySummary,
		NotifyOnConflict:    req.NotifyOnConflict,
		ReminderMinutes:     req.ReminderMinutes,
	})

	if err != nil {
		if err.Error() == "webhook_not_found" {
			errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "Webhook配置不存在或无权访问")
			utils.ErrorFrom(c, errResp)
		} else {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "更新Webhook配置失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}

	utils.OK(c, config)
}

// DeleteWebhookConfig 删除Webhook配置
// @Summary 删除Webhook配置
// @Description 删除指定Webhook配置
// @Tags webhook
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "配置ID"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /webhooks/{id} [delete]
func (h *WebhookHandler) DeleteWebhookConfig(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	svc := services.GetWebhookService()
	err := svc.DeleteWebhookConfig(id, userID.(string))

	if err != nil {
		if err.Error() == "webhook_not_found" {
			errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "Webhook配置不存在或无权访问")
			utils.ErrorFrom(c, errResp)
		} else {
			errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "删除Webhook配置失败", err.Error())
			utils.ErrorFrom(c, errResp)
		}
		return
	}

	utils.OK(c, gin.H{"deleted": true})
}
