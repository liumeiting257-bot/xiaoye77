package models

import (
	"time"

	"gorm.io/gorm"
)

type WebhookConfig struct {
	ID                  string         `json:"id" gorm:"primaryKey"`
	UserID              string         `json:"userId"`
	User                User           `json:"user" gorm:"foreignKey:UserID"`
	Platform            string         `json:"platform"`
	WebhookUrl          string         `json:"webhookUrl" gorm:"type:text"`
	Name                *string        `json:"name"`
	IsPrimary           bool           `json:"isPrimary" gorm:"default:true"`
	IsBackup            bool           `json:"isBackup" gorm:"default:false"`
	IsActive            bool           `json:"isActive" gorm:"default:true"`
	NotifyOnCreate      bool           `json:"notifyOnCreate" gorm:"default:true"`
	NotifyOnUpdate      bool           `json:"notifyOnUpdate" gorm:"default:true"`
	NotifyOnCancel      bool           `json:"notifyOnCancel" gorm:"default:true"`
	NotifyOnReminder    bool           `json:"notifyOnReminder" gorm:"default:true"`
	NotifyDailySummary  bool           `json:"notifyDailySummary" gorm:"default:true"`
	NotifyWeeklySummary bool           `json:"notifyWeeklySummary" gorm:"default:true"`
	NotifyOnConflict    bool           `json:"notifyOnConflict" gorm:"default:true"`
	ReminderMinutes     int            `json:"reminderMinutes" gorm:"default:30"`
	LastTestedAt        *time.Time     `json:"lastTestedAt"`
	TestStatus          *string        `json:"testStatus"`
	TestMessage         *string        `json:"testMessage" gorm:"type:text"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
}

type WebhookLog struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	ScheduleID      string    `json:"scheduleId"`
	Schedule        Schedule  `json:"schedule" gorm:"foreignKey:ScheduleID"`
	WebhookConfigID string    `json:"webhookConfigId"`
	Platform        string    `json:"platform"`
	WebhookUrl      string    `json:"webhookUrl" gorm:"type:text"`
	EventType       string    `json:"eventType"`
	Payload         string    `json:"payload" gorm:"type:json"` // JSON string
	Response        *string   `json:"response" gorm:"type:json"`
	StatusCode      *int      `json:"statusCode"`
	Status          string    `json:"status"`
	RetryCount      int       `json:"retryCount" gorm:"default:0"`
	ErrorMessage    *string   `json:"errorMessage" gorm:"type:text"`
	SentAt          time.Time `json:"sentAt"`
	ResponseTime    *int      `json:"responseTime"`
}
