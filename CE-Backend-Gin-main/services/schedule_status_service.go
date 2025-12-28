package services

import (
	"log"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
)

type ScheduleStatusService struct{}

var scheduleStatusServiceInstance *ScheduleStatusService

func GetScheduleStatusService() *ScheduleStatusService {
	if scheduleStatusServiceInstance == nil {
		scheduleStatusServiceInstance = &ScheduleStatusService{}
	}
	return scheduleStatusServiceInstance
}

func (s *ScheduleStatusService) sendCompletionPrompt(schedule models.Schedule, prompt string) {
	now := time.Now().UTC()

	var wechatTemp models.UserWechatTemp
	err := database.DB.Where("user_id = ?", schedule.UserID).First(&wechatTemp).Error
	wechatUserID := ""
	if err == nil {
		wechatUserID = wechatTemp.WechatUserID
	}

	wechatService := GetWechatNotificationService()

	channel := "wechat"
	status := "sent"
	var sentAt *time.Time
	var errMsg *string

	if err := wechatService.SendScheduleStatusPrompt(schedule, schedule.User, wechatUserID, prompt); err != nil {
		log.Printf("Failed to send completion prompt: %v", err)
		status = "failed"
		msg := err.Error()
		errMsg = &msg
	} else {
		sentAt = &now
	}

	notificationLog := models.NotificationLog{
		ID:         uuid.New().String(),
		UserID:     schedule.UserID,
		ScheduleID: &schedule.ID,
		Title:      prompt,
		Content:    schedule.Title,
		Channel:    channel,
		Status:     status,
		SentAt:     sentAt,
		Error:      errMsg,
	}

	if err := database.DB.Create(&notificationLog).Error; err != nil {
		log.Printf("Failed to create notification log: %v", err)
	}
}

// UpdateScheduleStatuses 定时更新日程状态
func (s *ScheduleStatusService) UpdateScheduleStatuses() {
	now := time.Now().UTC()

	// 1. 将已到达开始时间但状态为 pending 的日程更新为 in_progress
	result := database.DB.Model(&models.Schedule{}).
		Where("status = ? AND start_time <= ?", "pending", now).
		Update("status", "in_progress")

	if result.Error != nil {
		log.Printf("Failed to update schedules to in_progress: %v", result.Error)
	} else if result.RowsAffected > 0 {
		log.Printf("Updated %d schedules to in_progress", result.RowsAffected)
	}

	// 2. 已到结束时间但未完成：发送提示，不自动完成
	var endedSchedules []models.Schedule
	if err := database.DB.
		Where("status = ? AND end_time IS NOT NULL AND end_time <= ? AND completion_notified_at IS NULL", "in_progress", now).
		Preload("User").
		Find(&endedSchedules).Error; err != nil {
		log.Printf("Failed to fetch ended schedules for notification: %v", err)
	} else {
		for _, sch := range endedSchedules {
			s.sendCompletionPrompt(sch, "日程已结束，请手动切换完成状态")
			database.DB.Model(&models.Schedule{}).Where("id = ?", sch.ID).Update("completion_notified_at", now)
		}
	}

	// 3. 无结束时间：开始时间+3天提醒用户手动切换
	noEndCutoff := now.Add(-72 * time.Hour)
	var noEndSchedules []models.Schedule
	if err := database.DB.
		Where("status = ? AND end_time IS NULL AND start_time <= ? AND completion_notified_at IS NULL", "in_progress", noEndCutoff).
		Preload("User").
		Find(&noEndSchedules).Error; err != nil {
		log.Printf("Failed to fetch no-end schedules for notification: %v", err)
	} else {
		for _, sch := range noEndSchedules {
			s.sendCompletionPrompt(sch, "日程是否结束，请手动切换状态")
			database.DB.Model(&models.Schedule{}).Where("id = ?", sch.ID).Update("completion_notified_at", now)
		}
	}

	// 4. 提示后超过3天仍未完成，标记为 failed
	failThreshold := now.Add(-72 * time.Hour)
	var toFail []models.Schedule
	if err := database.DB.
		Where("completion_notified_at IS NOT NULL AND completion_notified_at <= ? AND status NOT IN ?", failThreshold, []string{"completed", "failed"}).
		Preload("User").
		Find(&toFail).Error; err != nil {
		log.Printf("Failed to fetch schedules to mark failed: %v", err)
	} else {
		for _, sch := range toFail {
			// 先发送失败通知
			s.sendCompletionPrompt(sch, "事件未完成")
			// 再标记为 failed
			database.DB.Model(&models.Schedule{}).Where("id = ?", sch.ID).Update("status", "failed")
		}
	}
}

// GetScheduleStatusSummary 获取日程状态统计（可选，用于监控）
func (s *ScheduleStatusService) GetScheduleStatusSummary() map[string]int64 {
	summary := make(map[string]int64)

	var count int64

	// 统计各状态数量
	database.DB.Model(&models.Schedule{}).Where("status = ?", "pending").Count(&count)
	summary["pending"] = count

	database.DB.Model(&models.Schedule{}).Where("status = ?", "in_progress").Count(&count)
	summary["in_progress"] = count

	database.DB.Model(&models.Schedule{}).Where("status = ?", "completed").Count(&count)
	summary["completed"] = count

	database.DB.Model(&models.Schedule{}).Where("status = ?", "failed").Count(&count)
	summary["failed"] = count

	return summary
}
