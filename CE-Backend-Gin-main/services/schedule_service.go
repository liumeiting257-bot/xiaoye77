package services

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type ScheduleService struct{}

var scheduleServiceInstance *ScheduleService

func GetScheduleService() *ScheduleService {
	if scheduleServiceInstance == nil {
		scheduleServiceInstance = &ScheduleService{}
	}
	return scheduleServiceInstance
}

// RecurrenceConfig 重复规则配置
type RecurrenceConfig struct {
	Frequency string   `json:"frequency"` // DAILY, WEEKLY, MONTHLY, YEARLY
	Interval  int      `json:"interval"`  // 间隔（每隔多少天/周/月），默认 1
	ByDay     []string `json:"by_day"`    // 仅在周几（如 ["MO", "WE", "FR"]）
	Until     *string  `json:"until"`     // 截止日期（RFC3339 格式）
	Count     *int     `json:"count"`     // 重复次数
}

// RecurrenceField 用于兼容字符串和对象两种格式
type RecurrenceField struct {
	*RecurrenceConfig
}

// UnmarshalJSON 自定义反序列化，支持字符串和对象
func (r *RecurrenceField) UnmarshalJSON(data []byte) error {
	// 尝试作为对象解析
	var config RecurrenceConfig
	if err := json.Unmarshal(data, &config); err == nil {
		r.RecurrenceConfig = &config
		return nil
	}

	// 尝试作为字符串解析
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	// 字符串为空则返回 nil
	if str == "" {
		r.RecurrenceConfig = nil
		return nil
	}

	// 先尝试解析为 JSON 字符串格式
	if err := json.Unmarshal([]byte(str), &config); err == nil {
		r.RecurrenceConfig = &config
		return nil
	}

	// 然后尝试解析为 RRULE 格式字符串（如 FREQ=WEEKLY;INTERVAL=1;BYDAY=SU）
	config = parseRRuleToConfig(str)
	r.RecurrenceConfig = &config
	return nil
}

// parseRRuleToConfig 将 RRULE 字符串转换为 RecurrenceConfig
func parseRRuleToConfig(rrule string) RecurrenceConfig {
	config := RecurrenceConfig{Interval: 1}

	// Split by semicolon
	parts := strings.Split(rrule, ";")
	for _, part := range parts {
		kv := strings.Split(strings.TrimSpace(part), "=")
		if len(kv) != 2 {
			continue
		}
		key, value := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])

		switch key {
		case "FREQ":
			config.Frequency = value
		case "INTERVAL":
			if val, err := strconv.Atoi(value); err == nil {
				config.Interval = val
			}
		case "BYDAY":
			config.ByDay = strings.Split(value, ",")
		case "UNTIL":
			if t, err := time.Parse("20060102T150405Z", value); err == nil {
				formatted := t.Format(time.RFC3339)
				config.Until = &formatted
			}
		case "COUNT":
			if val, err := strconv.Atoi(value); err == nil {
				config.Count = &val
			}
		}
	}

	return config
}

// ScheduleRequest 统一的日程请求结构体（创建和修改共用）
type ScheduleRequest struct {
	ID           *string                `json:"id"` // 仅在修改时使用
	Title        *string                `json:"title"`
	Description  *string                `json:"description"`
	StartTime    *time.Time             `json:"startTime"`
	EndTime      *time.Time             `json:"endTime"`
	Location     *string                `json:"location"`
	Type         *string                `json:"type"`
	Priority     *string                `json:"priority"`
	Status       *string                `json:"status"`
	Participants *string                `json:"participants"`
	Notes        *string                `json:"notes"`
	AllDay       *bool                  `json:"allDay"`
	Recurrence   *RecurrenceField       `json:"recurrence"` // 重复规则（支持对象或字符串）
	Attachments  *string                `json:"attachments"`
	RemindBefore *int                   `json:"remindBefore"` // 提前多少分钟提醒，0或null表示不提醒
	CustomFields map[string]interface{} `json:"customFields"` // 自定义字段
}

// CreateSchedule creates a new schedule
func (s *ScheduleService) CreateSchedule(args string, userID string) (string, error) {
	var params ScheduleRequest

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	// Validate required fields
	if params.Title == nil || *params.Title == "" {
		return "", nil
	}
	if params.StartTime == nil {
		return "", nil
	}

	// Handle recurrence by delegating to RecurrenceService
	if params.Recurrence != nil && params.Recurrence.Frequency != "" {
		recurrenceService := GetRecurrenceService()
		return recurrenceService.CreateRecurringSchedule(params, userID)
	}

	// Ensure times are in UTC
	startTime := params.StartTime.UTC()
	var endTime *time.Time
	if params.EndTime != nil {
		et := params.EndTime.UTC()
		endTime = &et
	}

	schedule := models.Schedule{
		ID:           uuid.New().String(),
		Title:        *params.Title,
		Description:  params.Description,
		StartTime:    startTime,
		EndTime:      endTime,
		Location:     params.Location,
		Type:         stringOrDefault(params.Type, "task"),
		Priority:     stringOrDefault(params.Priority, "medium"),
		Status:       stringOrDefault(params.Status, "pending"),
		UserID:       userID,
		CustomFields: datatypes.JSONMap(params.CustomFields),
	}

	if err := database.DB.Create(&schedule).Error; err != nil {
		return "", err
	}

	// Create reminder (default 15 minutes before, can be customized)
	// If remindBefore is 0 or null, don't create reminder
	remindMinutes := 15
	if params.RemindBefore != nil {
		if *params.RemindBefore == 0 {
			// Explicitly set to 0, don't create reminder
			log.Printf("Reminder disabled for schedule %s (remindBefore=0)", schedule.ID)
			return "Schedule created successfully with ID: " + schedule.ID, nil
		}
		remindMinutes = *params.RemindBefore
	}

	// Create reminder
	reminderService := GetReminderService()
	if err := reminderService.CreateReminder(schedule.ID, startTime, remindMinutes); err != nil {
		log.Printf("Failed to create reminder: %v", err)
	}

	return "Schedule created successfully with ID: " + schedule.ID, nil
}

// UpdateSchedule updates an existing schedule
func (s *ScheduleService) UpdateSchedule(args string, userID string) (string, error) {
	var params ScheduleRequest

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	// Validate ID is provided for update
	if params.ID == nil || *params.ID == "" {
		return "", nil
	}

	var schedule models.Schedule
	if err := database.DB.Where("id = ? AND user_id = ?", *params.ID, userID).First(&schedule).Error; err != nil {
		return "Schedule not found or access denied", nil
	}

	// Update only provided fields (all are pointers, so we check for nil)
	if params.Title != nil && *params.Title != "" {
		schedule.Title = *params.Title
	}
	if params.Description != nil {
		schedule.Description = params.Description
	}
	if params.StartTime != nil {
		schedule.StartTime = params.StartTime.UTC()
	}
	if params.EndTime != nil {
		et := params.EndTime.UTC()
		schedule.EndTime = &et
	}
	if params.Location != nil {
		schedule.Location = params.Location
	}
	if params.Type != nil {
		schedule.Type = *params.Type
	}
	if params.Priority != nil {
		schedule.Priority = *params.Priority
	}
	if params.Status != nil {
		schedule.Status = *params.Status
	}
	// 完整传入 customFields，直接覆盖
	if params.CustomFields != nil {
		schedule.CustomFields = datatypes.JSONMap(params.CustomFields)
	}

	if err := database.DB.Save(&schedule).Error; err != nil {
		return "", err
	}

	// 如果开始时间被修改或指定了新的提醒时间，则更新关联的提醒
	if params.StartTime != nil || params.RemindBefore != nil {
		// 先软删除旧提醒
		if err := database.DB.Where("schedule_id = ?", *params.ID).Delete(&models.ScheduleReminder{}).Error; err != nil {
			log.Printf("Failed to delete old reminders: %v", err)
		}

		// 创建新提醒
		remindMinutes := 15 // 默认提前 15 分钟
		if params.RemindBefore != nil {
			if *params.RemindBefore == 0 {
				// 显式设置为 0，不创建提醒
				log.Printf("Reminder disabled for schedule %s (remindBefore=0)", *params.ID)
				return "Schedule updated successfully", nil
			}
			remindMinutes = *params.RemindBefore
		}

		reminderService := GetReminderService()
		if err := reminderService.CreateReminder(*params.ID, schedule.StartTime, remindMinutes); err != nil {
			log.Printf("Failed to create new reminder: %v", err)
		}
	}

	return "Schedule updated successfully", nil
}

// DeleteSchedule deletes a schedule
func (s *ScheduleService) DeleteSchedule(args string, userID string) (string, error) {
	var params struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	// 使用事务确保日程和关联提醒都被软删除
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 先软删除关联的提醒
	if err := tx.Where("schedule_id = ?", params.ID).Delete(&models.ScheduleReminder{}).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	// 再软删除日程（验证所有权）
	result := tx.Where("id = ? AND user_id = ?", params.ID, userID).Delete(&models.Schedule{})
	if result.Error != nil {
		tx.Rollback()
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		tx.Rollback()
		return "Schedule not found or access denied", nil
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	return "Schedule deleted successfully", nil
}

// GetSchedules retrieves schedules for a user with optional filters
func (s *ScheduleService) GetSchedules(args string, userID string) (string, error) {
	var params struct {
		StartTime *string `json:"startTime"`
		EndTime   *string `json:"endTime"`
		Limit     *int    `json:"limit"`
		Title     *string `json:"title"`
		Status    *string `json:"status"`
	}

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	query := database.DB.Where("user_id = ?", userID)

	if params.StartTime != nil {
		startTime, err := time.Parse(time.RFC3339, *params.StartTime)
		if err == nil {
			query = query.Where("start_time >= ?", startTime)
		}
	}

	if params.EndTime != nil {
		endTime, err := time.Parse(time.RFC3339, *params.EndTime)
		if err == nil {
			query = query.Where("start_time <= ?", endTime)
		}
	}

	if params.Title != nil && *params.Title != "" {
		query = query.Where("title LIKE ?", "%"+*params.Title+"%")
	}

	if params.Status != nil && *params.Status != "" {
		query = query.Where("status = ?", *params.Status)
	}

	if params.Limit != nil && *params.Limit > 0 {
		query = query.Limit(*params.Limit)
	}

	var schedules []models.Schedule
	if err := query.Preload("Reminders").Order("start_time desc").Find(&schedules).Error; err != nil {
		return "", err
	}

	// Convert to JSON string (array only)
	result, err := json.Marshal(schedules)
	if err != nil {
		return "", err
	}

	return string(result), nil
}

// GetScheduleCount returns total schedules for user with filters (no pagination)
func (s *ScheduleService) GetScheduleCount(args string, userID string) (string, error) {
	var params struct {
		StartTime *string `json:"startTime"`
		EndTime   *string `json:"endTime"`
		Title     *string `json:"title"`
		Status    *string `json:"status"`
	}

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	query := database.DB.Where("user_id = ?", userID)

	if params.StartTime != nil {
		startTime, err := time.Parse(time.RFC3339, *params.StartTime)
		if err == nil {
			query = query.Where("start_time >= ?", startTime)
		}
	}

	if params.EndTime != nil {
		endTime, err := time.Parse(time.RFC3339, *params.EndTime)
		if err == nil {
			query = query.Where("start_time <= ?", endTime)
		}
	}

	if params.Title != nil && *params.Title != "" {
		query = query.Where("title LIKE ?", "%"+*params.Title+"%")
	}

	if params.Status != nil && *params.Status != "" {
		query = query.Where("status = ?", *params.Status)
	}

	var total int64
	if err := query.Where("deleted_at IS NULL").Model(&models.Schedule{}).Count(&total).Error; err != nil {
		return "", err
	}

	resp := struct {
		Total int64 `json:"total"`
	}{Total: total}

	result, err := json.Marshal(resp)
	if err != nil {
		return "", err
	}

	return string(result), nil
}

// Helper function to return a string value or a default
func stringOrDefault(s *string, def string) string {
	if s != nil && *s != "" {
		return *s
	}
	return def
}

// ConvertRecurrenceToRRule converts RecurrenceConfig JSON to RRULE string
func ConvertRecurrenceToRRule(config *RecurrenceConfig) string {
	if config == nil || config.Frequency == "" {
		return ""
	}

	rrule := "FREQ=" + config.Frequency

	if config.Interval > 0 {
		rrule += fmt.Sprintf(";INTERVAL=%d", config.Interval)
	}

	if len(config.ByDay) > 0 {
		rrule += ";BYDAY=" + strings.Join(config.ByDay, ",")
	}

	if config.Until != nil && *config.Until != "" {
		// Convert RFC3339 to RRULE format (YYYYMMDDTHHmmssZ)
		if t, err := time.Parse(time.RFC3339, *config.Until); err == nil {
			rrule += ";UNTIL=" + t.UTC().Format("20060102T150405Z")
		}
	}

	if config.Count != nil && *config.Count > 0 {
		rrule += fmt.Sprintf(";COUNT=%d", *config.Count)
	}

	return rrule
}

// GetScheduleDetail 获取单个日程详情
func (s *ScheduleService) GetScheduleDetail(scheduleID, userID string) (string, error) {
	var schedule models.Schedule
	if err := database.DB.Where("id = ? AND user_id = ?", scheduleID, userID).Preload("Reminders").First(&schedule).Error; err != nil {
		return "", err
	}

	result, err := json.Marshal(schedule)
	if err != nil {
		return "", err
	}

	return string(result), nil
}

// GetUserReminders 获取用户的所有提醒记录
func (s *ScheduleService) GetUserReminders(userID string, status string, limit int) ([]models.ScheduleReminder, error) {
	// 构建查询 - 通过 schedule 关联查询
	query := database.DB.
		Joins("JOIN schedules ON schedules.id = schedule_reminders.schedule_id").
		Where("schedules.user_id = ?", userID).
		Preload("Schedule")

	// 根据状态过滤
	if status == "pending" {
		query = query.Where("schedule_reminders.reminded = ?", false)
	} else if status == "sent" {
		query = query.Where("schedule_reminders.reminded = ?", true)
	}
	// status == "all" 时不添加过滤条件

	// 限制返回数量
	if limit > 0 {
		query = query.Limit(limit)
	}

	var reminders []models.ScheduleReminder
	if err := query.Order("remind_at DESC").Find(&reminders).Error; err != nil {
		return nil, err
	}

	return reminders, nil
}
