package models

import (
	"time"

	"gorm.io/gorm"
)

// ScheduleReminder 日程提醒队列表（优化查询性能）
type ScheduleReminder struct {
	ID         string         `json:"id" gorm:"primaryKey"`
	ScheduleID string         `json:"scheduleId" gorm:"index:idx_schedule_id;not null"`
	RemindAt   time.Time      `json:"remindAt" gorm:"index:idx_remind_at_reminded;not null"`      // 提醒时间
	Reminded   bool           `json:"reminded" gorm:"index:idx_remind_at_reminded;default:false"` // 是否已提醒
	CreatedAt  time.Time      `json:"createdAt"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"` // 软删除字段

	// 关联关系
	Schedule Schedule `json:"schedule,omitempty" gorm:"foreignKey:ScheduleID"`
}
