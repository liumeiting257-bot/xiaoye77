package models

import (
	"time"

	"gorm.io/gorm"
)

// DailyTask 日常任务表
type DailyTask struct {
	ID          string         `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title"`
	Description *string        `json:"description" gorm:"type:text"`
	StartTime   *time.Time     `json:"startTime,omitempty"`          // 每天推荐做的时刻（如 06:00，存 1970-01-01 06:00:00）
	Status      string         `json:"status" gorm:"default:active"` // active/paused
	Category    *string        `json:"category"`                     // 可选分类
	Color       *string        `json:"color"`                        // 颜色标签
	UserID      string         `json:"userId"`
	User        User           `json:"-" gorm:"foreignKey:UserID"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// DailyTaskLog 打卡记录表
type DailyTaskLog struct {
	ID        string         `json:"id" gorm:"primaryKey"`
	TaskID    string         `json:"taskId" gorm:"index"`
	UserID    string         `json:"userId" gorm:"index"`
	Date      time.Time      `json:"date" gorm:"index;type:date"` // 日期部分（不含时间）
	Completed bool           `json:"completed" gorm:"default:false"`
	Note      *string        `json:"note" gorm:"type:text"`
	CreatedAt time.Time      `json:"createdAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Task *DailyTask `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}
