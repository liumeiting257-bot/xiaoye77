package services

import (
	"encoding/json"
	"fmt"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
)

type DailyTaskService struct{}

var dailyTaskServiceInstance *DailyTaskService

func GetDailyTaskService() *DailyTaskService {
	if dailyTaskServiceInstance == nil {
		dailyTaskServiceInstance = &DailyTaskService{}
	}
	return dailyTaskServiceInstance
}

// DailyTaskRequest 创建/更新日常任务的请求
type DailyTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	StartTime   *time.Time `json:"startTime"` // 推荐时刻（只取时分秒，日期设为 1970-01-01）
	Category    *string    `json:"category"`
	Color       *string    `json:"color"`
	Status      *string    `json:"status"` // active/paused
}

// CreateDailyTask 创建日常任务
func (s *DailyTaskService) CreateDailyTask(args string, userID string) (string, error) {
	var params DailyTaskRequest

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	var normalizedStartTime *time.Time
	if params.StartTime != nil {
		t := params.StartTime.UTC()
		normalized := time.Date(1970, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
		normalizedStartTime = &normalized
	}

	title := ""
	if params.Title != nil {
		title = *params.Title
	}

	task := models.DailyTask{
		ID:          uuid.New().String(),
		Title:       title,
		Description: params.Description,
		StartTime:   normalizedStartTime,
		Category:    params.Category,
		Color:       params.Color,
		Status:      "active",
		UserID:      userID,
	}

	if err := database.DB.Create(&task).Error; err != nil {
		return "", err
	}

	result, _ := json.Marshal(task)
	return string(result), nil
}

// GetDailyTasks 获取用户的日常任务列表
func (s *DailyTaskService) GetDailyTasks(userID string, status *string) (string, error) {
	var tasks []models.DailyTask
	query := database.DB.Where("user_id = ?", userID)

	if status != nil && *status != "" {
		query = query.Where("status = ?", *status)
	}

	if err := query.Order("created_at asc").Find(&tasks).Error; err != nil {
		return "", err
	}

	// 获取所有 log，按 taskID 建立 map
	var todayLogs []models.DailyTaskLog
	if err := database.DB.Where("user_id = ?", userID).Find(&todayLogs).Error; err != nil {
		return "", err
	}
	logMap := make(map[string][]models.DailyTaskLog)
	for _, l := range todayLogs {
		logMap[l.TaskID] = append(logMap[l.TaskID], l)
	}

	// 组装返回（新增 todayCompleted）
	resp := make([]map[string]interface{}, 0, len(tasks))
	now := time.Now()
	for _, t := range tasks {
		// 优先用 task.StartTime 的时区，否则用 task.UpdatedAt 的时区
		var loc *time.Location
		if t.StartTime != nil {
			loc = t.StartTime.Location()
		} else {
			loc = t.UpdatedAt.Location()
		}

		// 在该时区下判断"今天"
		localNow := now.In(loc)
		todayYear, todayMonth, todayDay := localNow.Year(), localNow.Month(), localNow.Day()

		// 查找今天是否有 completed=true 的 log
		todayCompleted := false
		if logs, ok := logMap[t.ID]; ok {
			for _, l := range logs {
				if l.Completed {
					logLocalTime := l.CreatedAt.In(loc)
					if logLocalTime.Year() == todayYear && logLocalTime.Month() == todayMonth && logLocalTime.Day() == todayDay {
						todayCompleted = true
						break
					}
				}
			}
		}

		m := map[string]interface{}{}
		b, _ := json.Marshal(t)
		json.Unmarshal(b, &m)
		m["todayCompleted"] = todayCompleted
		resp = append(resp, m)
	}

	result, _ := json.Marshal(resp)
	return string(result), nil
}

// GetDailyTaskDetail 获取单个日常任务详情
func (s *DailyTaskService) GetDailyTaskDetail(taskID string, userID string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	result, _ := json.Marshal(task)
	return string(result), nil
}

// UpdateDailyTask 更新日常任务
func (s *DailyTaskService) UpdateDailyTask(taskID string, args string, userID string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	var params DailyTaskRequest
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	// 更新各字段（仅当不为 nil 时）
	if params.Title != nil && *params.Title != "" {
		task.Title = *params.Title
	}
	if params.Description != nil {
		task.Description = params.Description
	}
	if params.Category != nil {
		task.Category = params.Category
	}
	if params.Color != nil {
		task.Color = params.Color
	}
	if params.StartTime != nil {
		t := params.StartTime.UTC()
		normalized := time.Date(1970, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
		task.StartTime = &normalized
	}

	if err := database.DB.Save(&task).Error; err != nil {
		return "", err
	}

	result, _ := json.Marshal(task)
	return string(result), nil
}

// UpdateDailyTaskStatus 更新日常任务状态（active/paused）
func (s *DailyTaskService) UpdateDailyTaskStatus(taskID string, status string, userID string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	if status != "active" && status != "paused" {
		return "", fmt.Errorf("invalid status: %s", status)
	}

	task.Status = status
	if err := database.DB.Save(&task).Error; err != nil {
		return "", err
	}

	result, _ := json.Marshal(task)
	return string(result), nil
}

// DeleteDailyTask 删除日常任务（软删除）
func (s *DailyTaskService) DeleteDailyTask(taskID string, userID string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	if err := database.DB.Delete(&task).Error; err != nil {
		return "", err
	}

	return "Daily task deleted successfully", nil
}

// LogCompletion 记录打卡（标记今天是否完成）
func (s *DailyTaskService) LogCompletion(taskID string, userID string, completed bool, note *string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	// 获取今天的日期（不含时间）
	today := time.Now().UTC()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)

	// 查询今天是否已有记录
	var log models.DailyTaskLog
	result := database.DB.Where("task_id = ? AND date = ?", taskID, todayDate).First(&log)

	if result.Error == nil {
		// 存在则更新
		log.Completed = completed
		log.Note = note
		if err := database.DB.Save(&log).Error; err != nil {
			return "", err
		}
	} else {
		// 不存在则创建
		log = models.DailyTaskLog{
			ID:        uuid.New().String(),
			TaskID:    taskID,
			UserID:    userID,
			Date:      todayDate,
			Completed: completed,
			Note:      note,
		}
		if err := database.DB.Create(&log).Error; err != nil {
			return "", err
		}
	}

	result_json, _ := json.Marshal(log)
	return string(result_json), nil
}

// CancelTodayLog 取消今日打卡（软删除）
func (s *DailyTaskService) CancelTodayLog(taskID string, userID string) (string, error) {
	// 计算今天 UTC 日期边界（按用户时区可选，先按 UTC）
	today := time.Now().UTC()
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)

	var log models.DailyTaskLog
	if err := database.DB.Where("task_id = ? AND user_id = ? AND date >= ? AND date < ?", taskID, userID, start, end).First(&log).Error; err != nil {
		return "", fmt.Errorf("today log not found")
	}

	if err := database.DB.Delete(&log).Error; err != nil {
		return "", err
	}
	return "Today log cancelled", nil
}

// GetLogs 获取日常任务的打卡记录
func (s *DailyTaskService) GetLogs(taskID string, userID string, days int) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	// 计算起始日期（days 天前）
	now := time.Now().UTC()
	startDate := time.Date(now.Year(), now.Month(), now.Day()-days+1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)

	var logs []models.DailyTaskLog
	if err := database.DB.Where("task_id = ? AND date >= ? AND date < ?", taskID, startDate, endDate).
		Order("date desc").
		Find(&logs).Error; err != nil {
		return "", err
	}

	result, _ := json.Marshal(logs)
	return string(result), nil
}

// GetStats 获取日常任务的统计信息
func (s *DailyTaskService) GetStats(taskID string, userID string) (string, error) {
	var task models.DailyTask
	if err := database.DB.Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error; err != nil {
		return "", fmt.Errorf("task not found")
	}

	// 计算本月统计
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC)

	var totalDays int64
	var completedDays int64
	var consecutiveDays int64

	// 本月总天数
	database.DB.Model(&models.DailyTaskLog{}).
		Where("task_id = ? AND date >= ? AND date < ?", taskID, monthStart, monthEnd).
		Count(&totalDays)

	// 本月完成天数
	database.DB.Model(&models.DailyTaskLog{}).
		Where("task_id = ? AND date >= ? AND date < ? AND completed = ?", taskID, monthStart, monthEnd, true).
		Count(&completedDays)

	// 计算连续打卡天数（从今天往前）
	var logs []models.DailyTaskLog
	database.DB.Where("task_id = ?", taskID).Order("date desc").Limit(100).Find(&logs)

	currentDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	for _, log := range logs {
		if log.Completed && log.Date.Equal(currentDate) {
			consecutiveDays++
			currentDate = currentDate.AddDate(0, 0, -1)
		} else {
			break
		}
	}

	stats := map[string]interface{}{
		"taskId":          taskID,
		"title":           task.Title,
		"monthTotal":      totalDays,
		"monthCompleted":  completedDays,
		"completionRate":  calculateRate(completedDays, totalDays),
		"consecutiveDays": consecutiveDays,
	}

	result, _ := json.Marshal(stats)
	return string(result), nil
}

func calculateRate(completed, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(completed*100) / float64(total)
}
