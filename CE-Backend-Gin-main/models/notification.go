package models

import (
	"time"
)

type NotificationLog struct {
	ID         string     `json:"id" gorm:"primaryKey"`
	Title      string     `json:"title"`
	Content    string     `json:"content" gorm:"type:text"`
	Channel    string     `json:"channel"`
	Platform   *string    `json:"platform"`
	Status     string     `json:"status" gorm:"default:pending"`
	Error      *string    `json:"error" gorm:"type:text"`
	RetryCount int        `json:"retryCount" gorm:"default:0"`
	ScheduleID *string    `json:"scheduleId"`
	Schedule   *Schedule  `json:"schedule" gorm:"foreignKey:ScheduleID"`
	UserID     string     `json:"userId"`
	User       User       `json:"user" gorm:"foreignKey:UserID"`
	SentAt     *time.Time `json:"sentAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type ScheduleParseHistory struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	RawContent string    `json:"rawContent" gorm:"type:text"`
	ParsedData *string   `json:"parsedData" gorm:"type:json"`
	Status     string    `json:"status" gorm:"default:pending"`
	Source     string    `json:"source" gorm:"default:api"`
	Error      *string   `json:"error" gorm:"type:text"`
	ScheduleID *string   `json:"scheduleId"`
	Schedule   *Schedule `json:"schedule" gorm:"foreignKey:ScheduleID"`
	UserID     string    `json:"userId"`
	User       User      `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt  time.Time `json:"createdAt"`
}
