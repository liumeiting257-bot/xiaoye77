package services

import (
	"errors"

	"gorm.io/gorm"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
)

// WebhookService handles webhook business logic
type WebhookService struct{}

var webhookServiceInstance *WebhookService

func NewWebhookService() *WebhookService {
	return &WebhookService{}
}

// GetWebhookService returns singleton WebhookService instance
func GetWebhookService() *WebhookService {
	if webhookServiceInstance == nil {
		webhookServiceInstance = &WebhookService{}
	}
	return webhookServiceInstance
}

// CreateWebhookConfigRequest for creating webhook
type CreateWebhookConfigRequest struct {
	Platform   string
	WebhookUrl string
	Name       *string
}

// UpdateWebhookConfigRequest for updating webhook
type UpdateWebhookConfigRequest struct {
	Platform            *string
	WebhookUrl          *string
	Name                *string
	IsActive            *bool
	NotifyOnCreate      *bool
	NotifyOnUpdate      *bool
	NotifyOnCancel      *bool
	NotifyOnReminder    *bool
	NotifyDailySummary  *bool
	NotifyWeeklySummary *bool
	NotifyOnConflict    *bool
	ReminderMinutes     *int
}

// CreateWebhookConfig creates a new webhook configuration
func (s *WebhookService) CreateWebhookConfig(userID string, req CreateWebhookConfigRequest) (*models.WebhookConfig, error) {
	config := models.WebhookConfig{
		ID:         uuid.New().String(),
		UserID:     userID,
		Platform:   req.Platform,
		WebhookUrl: req.WebhookUrl,
		Name:       req.Name,
	}

	if err := database.DB.Create(&config).Error; err != nil {
		return nil, err
	}

	return &config, nil
}

// GetWebhookConfigs retrieves all webhook configurations for a user
func (s *WebhookService) GetWebhookConfigs(userID string) ([]models.WebhookConfig, error) {
	var configs []models.WebhookConfig
	if err := database.DB.Where("user_id = ?", userID).Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

// GetWebhookConfigByID retrieves a specific webhook configuration
func (s *WebhookService) GetWebhookConfigByID(configID string, userID string) (*models.WebhookConfig, error) {
	var config models.WebhookConfig
	if err := database.DB.Where("id = ? AND user_id = ?", configID, userID).First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("webhook_not_found")
		}
		return nil, err
	}
	return &config, nil
}

// UpdateWebhookConfig updates webhook configuration
func (s *WebhookService) UpdateWebhookConfig(configID string, userID string, req UpdateWebhookConfigRequest) (*models.WebhookConfig, error) {
	var config models.WebhookConfig
	if err := database.DB.Where("id = ? AND user_id = ?", configID, userID).First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("webhook_not_found")
		}
		return nil, err
	}

	updates := make(map[string]interface{})
	if req.Platform != nil {
		updates["platform"] = *req.Platform
	}
	if req.WebhookUrl != nil {
		updates["webhook_url"] = *req.WebhookUrl
	}
	if req.Name != nil {
		updates["name"] = req.Name
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.NotifyOnCreate != nil {
		updates["notify_on_create"] = *req.NotifyOnCreate
	}
	if req.NotifyOnUpdate != nil {
		updates["notify_on_update"] = *req.NotifyOnUpdate
	}
	if req.NotifyOnCancel != nil {
		updates["notify_on_cancel"] = *req.NotifyOnCancel
	}
	if req.NotifyOnReminder != nil {
		updates["notify_on_reminder"] = *req.NotifyOnReminder
	}
	if req.NotifyDailySummary != nil {
		updates["notify_daily_summary"] = *req.NotifyDailySummary
	}
	if req.NotifyWeeklySummary != nil {
		updates["notify_weekly_summary"] = *req.NotifyWeeklySummary
	}
	if req.NotifyOnConflict != nil {
		updates["notify_on_conflict"] = *req.NotifyOnConflict
	}
	if req.ReminderMinutes != nil {
		updates["reminder_minutes"] = *req.ReminderMinutes
	}

	if err := database.DB.Model(&config).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &config, nil
}

// DeleteWebhookConfig deletes a webhook configuration
func (s *WebhookService) DeleteWebhookConfig(configID string, userID string) error {
	var config models.WebhookConfig
	if err := database.DB.Where("id = ? AND user_id = ?", configID, userID).First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("webhook_not_found")
		}
		return err
	}

	if err := database.DB.Delete(&config).Error; err != nil {
		return err
	}

	return nil
}
