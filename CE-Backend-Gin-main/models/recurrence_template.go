package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// RecurrenceTemplate stores recurring rule and base fields for generating schedule instances.
type RecurrenceTemplate struct {
	ID           string            `json:"id" gorm:"primaryKey"`
	UserID       string            `json:"userId" gorm:"column:user_id;index"`
	Rule         string            `json:"rule" gorm:"type:text;not null"`
	Timezone     *string           `json:"timezone,omitempty"`
	Title        string            `json:"title"`
	Description  *string           `json:"description" gorm:"type:text"`
	StartTime    time.Time         `json:"startTime"`
	EndTime      *time.Time        `json:"endTime"`
	Location     *string           `json:"location"`
	Type         string            `json:"type" gorm:"default:task"`
	Priority     string            `json:"priority" gorm:"default:medium"`
	Status       string            `json:"status" gorm:"default:pending"`
	RemindBefore *int              `json:"remindBefore"`
	CustomFields datatypes.JSONMap `json:"customFields" gorm:"type:jsonb;default:'{}'"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt    `json:"-" gorm:"index"`
}
