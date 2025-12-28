package services

import (
	"log"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
)

type ReminderService struct{}

var reminderServiceInstance *ReminderService

func GetReminderService() *ReminderService {
	if reminderServiceInstance == nil {
		reminderServiceInstance = &ReminderService{}
	}
	return reminderServiceInstance
}

// CreateReminder 创建提醒（在创建日程时调用）
func (s *ReminderService) CreateReminder(scheduleID string, startTime time.Time, remindMinutes int) error {
	// 计算提醒时间并转换为 UTC
	remindAt := startTime.Add(-time.Duration(remindMinutes) * time.Minute).UTC()
	now := time.Now().UTC()

	log.Printf("Creating reminder: scheduleID=%s, startTime=%s, remindMinutes=%d, remindAt=%s, now=%s",
		scheduleID, startTime.Format(time.RFC3339), remindMinutes, remindAt.Format(time.RFC3339), now.Format(time.RFC3339))

	// 如果提醒时间已经过了，直接跳过
	if remindAt.Before(now) {
		log.Printf("Reminder time is in the past, skipping creation: remindAt=%s < now=%s",
			remindAt.Format(time.RFC3339), now.Format(time.RFC3339))
		return nil
	}

	reminder := models.ScheduleReminder{
		ID:         uuid.New().String(),
		ScheduleID: scheduleID,
		RemindAt:   remindAt,
		Reminded:   false,
	}

	err := database.DB.Create(&reminder).Error
	if err != nil {
		log.Printf("Failed to create reminder: %v", err)
		return err
	}

	log.Printf("Reminder created successfully: ID=%s, RemindAt=%s", reminder.ID, reminder.RemindAt.Format(time.RFC3339))
	return nil
}

// CheckAndSendReminders Cron 任务：检查并发送提醒（每分钟执行）
func (s *ReminderService) CheckAndSendReminders() {
	now := time.Now().UTC()

	var reminders []models.ScheduleReminder
	// 关键查询：只查询需要提醒且未提醒的记录
	err := database.DB.
		Preload("Schedule").
		Preload("Schedule.User").
		Where("remind_at <= ? AND reminded = ?", now, false).
		Limit(1000). // 防止一次处理过多
		Find(&reminders).Error

	if err != nil {
		log.Printf("Failed to fetch reminders: %v", err)
		return
	}

	if len(reminders) == 0 {
		return
	}

	log.Printf("Found %d reminders to send", len(reminders))

	// 并发发送提醒
	for _, reminder := range reminders {
		go s.sendReminderNotification(&reminder)
	}
}

// sendReminderNotification 发送提醒通知
func (s *ReminderService) sendReminderNotification(reminder *models.ScheduleReminder) {
	schedule := reminder.Schedule
	user := schedule.User

	// 查询用户的企业微信绑定信息
	var wechatTemp models.UserWechatTemp
	err := database.DB.Where("user_id = ?", user.ID).First(&wechatTemp).Error

	var channel string
	var status string
	var sentAt *time.Time
	now := time.Now().UTC()

	// 发送企业微信通知
	wechatService := GetWechatNotificationService()
	wechatUserID := ""
	if err == nil {
		wechatUserID = wechatTemp.WechatUserID
	}

	if err := wechatService.SendScheduleReminder(schedule, user, wechatUserID); err != nil {
		log.Printf("Failed to send WeChat notification: %v", err)
		channel = "wechat"
		status = "failed"
	} else {
		channel = "wechat"
		status = "sent"
		sentAt = &now
		if wechatUserID == "" {
			log.Printf("User [%s] has no WeChat binding, sent without @mention", user.Email)
		}
	}

	// 记录通知日志
	notificationLog := models.NotificationLog{
		ID:         uuid.New().String(),
		UserID:     user.ID,
		ScheduleID: &schedule.ID,
		Title:      "日程提醒",
		Content:    schedule.Title,
		Channel:    channel,
		Status:     status,
		SentAt:     sentAt,
	}

	if err := database.DB.Create(&notificationLog).Error; err != nil {
		log.Printf("Failed to create notification log: %v", err)
	}

	// 标记为已提醒
	database.DB.Model(reminder).Update("reminded", true)
}

// UpdateReminder 更新提醒时间（日程修改时调用）
func (s *ReminderService) UpdateReminder(scheduleID string, newStartTime time.Time, remindMinutes int) error {
	// 删除旧提醒
	database.DB.Where("schedule_id = ? AND reminded = ?", scheduleID, false).Delete(&models.ScheduleReminder{})

	// 创建新提醒
	return s.CreateReminder(scheduleID, newStartTime, remindMinutes)
}

// DeleteReminder 删除提醒（日程删除时调用）
func (s *ReminderService) DeleteReminder(scheduleID string) error {
	return database.DB.Where("schedule_id = ?", scheduleID).Delete(&models.ScheduleReminder{}).Error
}

// CleanupOldReminders 清理已提醒的历史记录（可选，定期清理）
func (s *ReminderService) CleanupOldReminders() {
	// 删除 30 天前已提醒的记录
	cutoffTime := time.Now().UTC().AddDate(0, 0, -30)
	database.DB.Where("reminded = ? AND created_at < ?", true, cutoffTime).Delete(&models.ScheduleReminder{})
}
