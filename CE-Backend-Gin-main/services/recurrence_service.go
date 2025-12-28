package services

import (
	"fmt"
	"log"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// RecurrenceService handles creation and rolling generation of recurring schedules.
type RecurrenceService struct{}

var recurrenceServiceInstance *RecurrenceService

// GetRecurrenceService returns a singleton instance.
func GetRecurrenceService() *RecurrenceService {
	if recurrenceServiceInstance == nil {
		recurrenceServiceInstance = &RecurrenceService{}
	}
	return recurrenceServiceInstance
}

// CreateRecurringSchedule creates recurrence template and the first concrete instance in one transaction.
func (s *RecurrenceService) CreateRecurringSchedule(params ScheduleRequest, userID string) (string, error) {
	if params.Recurrence == nil || params.Recurrence.RecurrenceConfig == nil || params.Recurrence.Frequency == "" {
		return "", nil
	}

	// Convert RecurrenceConfig to RRULE string
	rruleString := ConvertRecurrenceToRRule(params.Recurrence.RecurrenceConfig)

	// Validate required fields
	if params.Title == nil || *params.Title == "" {
		return "", nil
	}
	if params.StartTime == nil {
		return "", nil
	}

	startTime := params.StartTime.UTC()
	var endTime *time.Time
	if params.EndTime != nil {
		et := params.EndTime.UTC()
		endTime = &et
	}

	// Default reminder minutes
	remindMinutes := 15
	if params.RemindBefore != nil {
		if *params.RemindBefore == 0 {
			remindMinutes = 0
		} else {
			remindMinutes = *params.RemindBefore
		}
	}

	// Start transaction
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	template := models.RecurrenceTemplate{
		ID:           uuid.New().String(),
		UserID:       userID,
		Rule:         rruleString,
		Title:        *params.Title,
		Description:  params.Description,
		StartTime:    startTime,
		EndTime:      endTime,
		Location:     params.Location,
		Type:         stringOrDefault(params.Type, "task"),
		Priority:     stringOrDefault(params.Priority, "medium"),
		Status:       stringOrDefault(params.Status, "pending"),
		RemindBefore: params.RemindBefore,
		CustomFields: datatypes.JSONMap(params.CustomFields),
	}

	if err := tx.Create(&template).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	// First instance derived from template
	iteration := 1
	instance := models.Schedule{
		ID:             uuid.New().String(),
		Title:          template.Title,
		Description:    template.Description,
		StartTime:      template.StartTime,
		EndTime:        template.EndTime,
		Location:       template.Location,
		Type:           template.Type,
		Priority:       template.Priority,
		Status:         template.Status,
		Recurrence:     &template.Rule,
		ParentID:       &template.ID,
		IterationIndex: &iteration,
		RemindBefore:   template.RemindBefore,
		CustomFields:   template.CustomFields,
		UserID:         userID,
	}

	if err := tx.Create(&instance).Error; err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	// Create reminder for first instance after transaction commit to avoid FK issues
	if remindMinutes > 0 {
		reminderService := GetReminderService()
		if err := reminderService.CreateReminder(instance.ID, instance.StartTime, remindMinutes); err != nil {
			log.Printf("Failed to create reminder for recurrence instance: %v", err)
		}
	}

	return "Recurring schedule created successfully with template ID: " + template.ID + ", first instance ID: " + instance.ID, nil
}

// GenerateNextInstance computes the next occurrence and creates a new schedule instance.
// Returns the new instance ID or empty string if no more occurrences.
func (s *RecurrenceService) GenerateNextInstance(currentInstance models.Schedule) (string, error) {
	if currentInstance.ParentID == nil || currentInstance.Recurrence == nil {
		return "", nil
	}

	// Load template (skip if deleted)
	var template models.RecurrenceTemplate
	if err := database.DB.Where("id = ?", *currentInstance.ParentID).First(&template).Error; err != nil {
		log.Printf("Failed to load recurrence template: %v", err)
		return "", err
	}

	// Skip if template is soft deleted
	if template.DeletedAt.Valid {
		log.Printf("Template %s is deleted, skipping generation", template.ID)
		return "", nil
	}

	// Parse RRULE and calculate next occurrence
	nextStart, hasNext := s.CalculateNextOccurrence(currentInstance.StartTime, template.Rule, template.Timezone)
	if !hasNext {
		log.Printf("No more occurrences for template %s", template.ID)
		return "", nil
	}

	// Calculate next end time if template has duration
	var nextEnd *time.Time
	if template.EndTime != nil && currentInstance.EndTime != nil {
		duration := template.EndTime.Sub(template.StartTime)
		endTime := nextStart.Add(duration)
		nextEnd = &endTime
	}

	// Create next instance
	nextIteration := *currentInstance.IterationIndex + 1
	nextInstance := models.Schedule{
		ID:             uuid.New().String(),
		Title:          template.Title,
		Description:    template.Description,
		StartTime:      nextStart,
		EndTime:        nextEnd,
		Location:       template.Location,
		Type:           template.Type,
		Priority:       template.Priority,
		Status:         template.Status,
		Recurrence:     &template.Rule,
		ParentID:       currentInstance.ParentID,
		IterationIndex: &nextIteration,
		RemindBefore:   template.RemindBefore,
		CustomFields:   template.CustomFields,
		UserID:         currentInstance.UserID,
	}

	if err := database.DB.Create(&nextInstance).Error; err != nil {
		log.Printf("Failed to create next instance: %v", err)
		return "", err
	}

	// Create reminder if enabled
	remindMinutes := 15
	if template.RemindBefore != nil {
		if *template.RemindBefore == 0 {
			return nextInstance.ID, nil
		}
		remindMinutes = *template.RemindBefore
	}

	reminderService := GetReminderService()
	if err := reminderService.CreateReminder(nextInstance.ID, nextInstance.StartTime, remindMinutes); err != nil {
		log.Printf("Failed to create reminder for next instance: %v", err)
	}

	return nextInstance.ID, nil
}

// CalculateNextOccurrence computes the next occurrence time based on RRULE.
// Returns (nextTime, true) if there's a next occurrence, or (zero, false) if done.
func (s *RecurrenceService) CalculateNextOccurrence(current time.Time, rrule string, timezone *string) (time.Time, bool) {
	// Parse RRULE (simplified MVP: FREQ=DAILY/WEEKLY/MONTHLY;INTERVAL=n;COUNT=n;UNTIL=...)
	parsed := parseRRule(rrule)

	// Apply timezone if provided
	loc := time.UTC
	if timezone != nil && *timezone != "" {
		if l, err := time.LoadLocation(*timezone); err == nil {
			loc = l
		}
	}

	currentInZone := current.In(loc)

	// Calculate next based on frequency
	var next time.Time
	switch parsed.Freq {
	case "DAILY":
		next = currentInZone.AddDate(0, 0, parsed.Interval)
	case "WEEKLY":
		next = currentInZone.AddDate(0, 0, 7*parsed.Interval)
	case "MONTHLY":
		next = currentInZone.AddDate(0, parsed.Interval, 0)
	default:
		log.Printf("Unsupported FREQ: %s", parsed.Freq)
		return time.Time{}, false
	}

	// Check UNTIL constraint
	if parsed.Until != nil && next.After(*parsed.Until) {
		return time.Time{}, false
	}

	// Check COUNT constraint (needs iteration tracking in template or instance metadata - simplified here)
	// For MVP, COUNT check would require storing current count in template or querying existing instances
	// Skipping detailed COUNT logic for now

	return next.UTC(), true
}

// RRuleData holds parsed RRULE fields
type RRuleData struct {
	Freq     string
	Interval int
	Count    *int
	Until    *time.Time
	ByDay    []string
}

// parseRRule parses a simplified RRULE string (MVP subset)
func parseRRule(rrule string) RRuleData {
	// Simple key=value parsing (FREQ=DAILY;INTERVAL=2;UNTIL=20260101T000000Z)
	// For production, use a proper RRULE parser library
	data := RRuleData{Interval: 1}

	// Split by semicolon
	parts := splitRRule(rrule)
	for _, part := range parts {
		kv := splitKeyValue(part)
		if len(kv) != 2 {
			continue
		}
		key, value := kv[0], kv[1]

		switch key {
		case "FREQ":
			data.Freq = value
		case "INTERVAL":
			if val, err := parseInt(value); err == nil {
				data.Interval = val
			}
		case "UNTIL":
			if t, err := time.Parse("20060102T150405Z", value); err == nil {
				data.Until = &t
			}
		case "COUNT":
			if val, err := parseInt(value); err == nil {
				data.Count = &val
			}
		}
	}

	return data
}

func splitRRule(s string) []string {
	var result []string
	current := ""
	for _, c := range s {
		if c == ';' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func splitKeyValue(s string) []string {
	for i, c := range s {
		if c == '=' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}

func parseInt(s string) (int, error) {
	var result int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			result = result*10 + int(c-'0')
		} else {
			return 0, nil
		}
	}
	return result, nil
}

// ScanAndGenerateInstances scans recurring schedules and generates next instances.
// This should be called periodically (e.g., every 5-15 minutes) by a scheduler.
func (s *RecurrenceService) ScanAndGenerateInstances() {
	log.Println("Running recurrence scan...")

	// Find instances that:
	// 1. Have a parent_id (are part of a recurring series)
	// 2. Have passed their start_time (are due or overdue)
	// 3. Not deleted
	now := time.Now().UTC()

	var instances []models.Schedule
	// Query instances with parent_id, start_time in the past, and not deleted
	// Limit to recent ones to avoid re-processing old completed tasks
	if err := database.DB.
		Where("parent_id IS NOT NULL").
		Where("start_time <= ?", now).
		Where("deleted_at IS NULL").
		Order("start_time DESC").
		Limit(100).
		Find(&instances).Error; err != nil {
		log.Printf("Failed to query recurring instances: %v", err)
		return
	}

	for _, instance := range instances {
		// Check if next instance already exists (prevent duplicate generation)
		nextIteration := *instance.IterationIndex + 1
		var existing models.Schedule
		err := database.DB.
			Where("parent_id = ? AND iteration_index = ?", instance.ParentID, nextIteration).
			First(&existing).Error

		if err == nil {
			// Next instance already exists, skip
			continue
		}

		// Generate next instance
		nextID, err := s.GenerateNextInstance(instance)
		if err != nil {
			log.Printf("Error generating next instance for %s: %v", instance.ID, err)
			continue
		}

		if nextID != "" {
			log.Printf("Generated next instance %s for template %s (iteration %d)", nextID, *instance.ParentID, nextIteration)
		} else {
			log.Printf("No more occurrences for template %s", *instance.ParentID)
		}
	}

	log.Println("Recurrence scan completed.")
}

// DeleteRecurrenceTemplate 删除重复日程模板及相关实例
// deleteInstances: "none"（只删模板）, "future"（删未来实例）, "all"（删所有实例）
// 返回：deletedCount（删除的实例数）, retainedCount（保留的实例数）, error
func (s *RecurrenceService) DeleteRecurrenceTemplate(templateID string, deleteInstances string, userID string) (int, int, error) {
	// 验证参数
	if deleteInstances != "none" && deleteInstances != "future" && deleteInstances != "all" {
		return 0, 0, fmt.Errorf("invalid deleteInstances parameter: %s", deleteInstances)
	}

	// 查询模板是否存在
	var template models.RecurrenceTemplate
	if err := database.DB.Where("id = ?", templateID).First(&template).Error; err != nil {
		return 0, 0, err
	}

	// 验证用户权限：模板归属
	if template.UserID != userID {
		return 0, 0, fmt.Errorf("access denied or template not found")
	}

	// 开启事务
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 软删除模板
	if err := tx.Delete(&template).Error; err != nil {
		tx.Rollback()
		return 0, 0, err
	}

	var deletedCount int64 = 0
	var retainedCount int64 = 0

	// 根据策略删除实例
	switch deleteInstances {
	case "none":
		// 只删模板，统计实例数
		tx.Model(&models.Schedule{}).Where("parent_id = ? AND user_id = ?", templateID, userID).Count(&retainedCount)

	case "future":
		// 删除未来的 pending 实例
		// 先软删除提醒
		tx.Exec("UPDATE schedule_reminders SET deleted_at = NOW() WHERE schedule_id IN (SELECT id FROM schedules WHERE parent_id = ? AND user_id = ? AND status = 'pending' AND deleted_at IS NULL)", templateID, userID)

		// 再软删除实例
		result := tx.Where("parent_id = ? AND user_id = ? AND status = ?", templateID, userID, "pending").Delete(&models.Schedule{})
		if result.Error != nil {
			tx.Rollback()
			return 0, 0, result.Error
		}
		deletedCount = result.RowsAffected

		// 统计保留的实例
		tx.Model(&models.Schedule{}).Where("parent_id = ? AND user_id = ?", templateID, userID).Count(&retainedCount)

	case "all":
		// 删除所有实例
		// 先软删除提醒
		tx.Exec("UPDATE schedule_reminders SET deleted_at = NOW() WHERE schedule_id IN (SELECT id FROM schedules WHERE parent_id = ? AND user_id = ? AND deleted_at IS NULL)", templateID, userID)

		// 再软删除所有实例
		result := tx.Where("parent_id = ? AND user_id = ?", templateID, userID).Delete(&models.Schedule{})
		if result.Error != nil {
			tx.Rollback()
			return 0, 0, result.Error
		}
		deletedCount = result.RowsAffected
		retainedCount = 0
	}

	if err := tx.Commit().Error; err != nil {
		return 0, 0, err
	}

	return int(deletedCount), int(retainedCount), nil
}

// RecurrenceTemplateResponse 重复日程模板响应结构
type RecurrenceTemplateResponse struct {
	ID             string                 `json:"id"`
	Rule           string                 `json:"rule"`
	Timezone       *string                `json:"timezone,omitempty"`
	Title          string                 `json:"title"`
	Description    *string                `json:"description,omitempty"`
	Location       *string                `json:"location,omitempty"`
	Type           string                 `json:"type"`
	Priority       string                 `json:"priority"`
	Status         string                 `json:"status"`
	RemindBefore   *int                   `json:"remindBefore,omitempty"`
	StartTime      time.Time              `json:"startTime"`
	EndTime        *time.Time             `json:"endTime,omitempty"`
	CustomFields   map[string]interface{} `json:"customFields,omitempty"`
	InstanceCount  int                    `json:"instanceCount"`
	CompletedCount int                    `json:"completedCount"`
	PendingCount   int                    `json:"pendingCount"`
	CreatedAt      time.Time              `json:"createdAt"`
	UpdatedAt      time.Time              `json:"updatedAt"`
}

// GetRecurrenceTemplates 获取用户的所有重复日程模板
func (s *RecurrenceService) GetRecurrenceTemplates(userID string) ([]RecurrenceTemplateResponse, error) {
	log.Printf("GetRecurrenceTemplates called with userID: %s", userID)

	// 直接按模板归属查询
	var templates []models.RecurrenceTemplate
	if err := database.DB.Where("user_id = ?", userID).Find(&templates).Error; err != nil {
		log.Printf("Failed to query templates: %v", err)
		return nil, err
	}

	log.Printf("Found %d templates for userID: %s", len(templates), userID)

	// 构建响应，确保返回空数组而非 nil
	responses := make([]RecurrenceTemplateResponse, 0)
	for _, template := range templates {
		// 统计实例数
		var instanceCount int64
		var completedCount int64
		var pendingCount int64

		database.DB.Model(&models.Schedule{}).
			Where("parent_id = ? AND user_id = ?", template.ID, userID).
			Count(&instanceCount)

		database.DB.Model(&models.Schedule{}).
			Where("parent_id = ? AND user_id = ? AND status = ?", template.ID, userID, "completed").
			Count(&completedCount)

		database.DB.Model(&models.Schedule{}).
			Where("parent_id = ? AND user_id = ? AND status = ?", template.ID, userID, "pending").
			Count(&pendingCount)

		// 转换 CustomFields
		customFields := make(map[string]interface{})
		if template.CustomFields != nil {
			for k, v := range template.CustomFields {
				customFields[k] = v
			}
		}

		responses = append(responses, RecurrenceTemplateResponse{
			ID:             template.ID,
			Rule:           template.Rule,
			Timezone:       template.Timezone,
			Title:          template.Title,
			Description:    template.Description,
			Location:       template.Location,
			Type:           template.Type,
			Priority:       template.Priority,
			Status:         template.Status,
			RemindBefore:   template.RemindBefore,
			StartTime:      template.StartTime,
			EndTime:        template.EndTime,
			CustomFields:   customFields,
			InstanceCount:  int(instanceCount),
			CompletedCount: int(completedCount),
			PendingCount:   int(pendingCount),
			CreatedAt:      template.CreatedAt,
			UpdatedAt:      template.UpdatedAt,
		})
	}

	return responses, nil
}

// UpdateRecurrenceTemplate 更新重复日程模板（前端传入完整数据）
func (s *RecurrenceService) UpdateRecurrenceTemplate(templateID string, params ScheduleRequest, userID string) error {
	// 查询模板是否存在
	var template models.RecurrenceTemplate
	if err := database.DB.Where("id = ?", templateID).First(&template).Error; err != nil {
		return fmt.Errorf("template not found")
	}

	// 验证用户权限：模板归属
	if template.UserID != userID {
		return fmt.Errorf("access denied or template not found")
	}

	// 转换 recurrence 为 RRULE 字符串
	var rruleString string
	if params.Recurrence != nil && params.Recurrence.RecurrenceConfig != nil && params.Recurrence.Frequency != "" {
		rruleString = ConvertRecurrenceToRRule(params.Recurrence.RecurrenceConfig)
	} else {
		// 如果没有传 recurrence，保持原有的
		rruleString = template.Rule
	}

	// 更新模板的所有字段（前端传入完整数据）
	updateData := map[string]interface{}{
		"rule":     rruleString,
		"title":    *params.Title,
		"location": params.Location,
		"type":     stringOrDefault(params.Type, "task"),
		"priority": stringOrDefault(params.Priority, "medium"),
		"status":   stringOrDefault(params.Status, "pending"),
	}

	// 处理可选字段
	if params.Description != nil {
		updateData["description"] = *params.Description
	}
	if params.StartTime != nil {
		updateData["start_time"] = params.StartTime.UTC()
	}
	if params.EndTime != nil {
		updateData["end_time"] = params.EndTime.UTC()
	}
	if params.RemindBefore != nil {
		updateData["remind_before"] = *params.RemindBefore
	}
	if params.CustomFields != nil {
		updateData["custom_fields"] = datatypes.JSONMap(params.CustomFields)
	}

	// 执行更新
	if err := database.DB.Model(&template).Updates(updateData).Error; err != nil {
		return err
	}

	return nil
}
