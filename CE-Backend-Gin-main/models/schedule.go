package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Schedule struct {
	ID                   string             `json:"id" gorm:"primaryKey"`
	Title                string             `json:"title"`
	Description          *string            `json:"description" gorm:"type:text"`
	StartTime            time.Time          `json:"startTime"`
	EndTime              *time.Time         `json:"endTime"`
	Location             *string            `json:"location"`
	Type                 string             `json:"type" gorm:"default:task"`
	Priority             string             `json:"priority" gorm:"default:medium"`
	Status               string             `json:"status" gorm:"default:pending"`
	Participants         *string            `json:"participants"`
	Notes                *string            `json:"notes" gorm:"type:text"`
	AllDay               bool               `json:"allDay" gorm:"default:false"`
	Recurrence           *string            `json:"recurrence"`
	Attachments          *string            `json:"attachments" gorm:"type:json"` // JSON string
	ParentID             *string            `json:"parentId,omitempty" gorm:"index;uniqueIndex:idx_parent_iteration,composite:parent_id,iteration_index"`
	IterationIndex       *int               `json:"iterationIndex,omitempty" gorm:"index;uniqueIndex:idx_parent_iteration,composite:parent_id,iteration_index"`
	RemindBefore         *int               `json:"remindBefore"` // 提前多少分钟提醒
	CompletionNotifiedAt *time.Time         `json:"completionNotifiedAt,omitempty"`
	CustomFields         datatypes.JSONMap  `json:"customFields" gorm:"type:jsonb;default:'{}'"`
	UserID               string             `json:"userId"`
	User                 User               `json:"-" gorm:"foreignKey:UserID"`
	Reminders            []ScheduleReminder `json:"reminders,omitempty" gorm:"foreignKey:ScheduleID"`
	CreatedAt            time.Time          `json:"createdAt"`
	UpdatedAt            time.Time          `json:"updatedAt"`
	DeletedAt            gorm.DeletedAt     `json:"-" gorm:"index"`
}
