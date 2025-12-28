package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserConfig struct {
	DailyScheduleDisplayInCalendar bool    `json:"dailyScheduleDisplayInCalendar" default:"true"`
	Use24HourFormat                bool    `json:"use24HourFormat" default:"false"`
	Timezone                       *string `json:"timezone,omitempty"`         // IANA 时区名称，如 Asia/Shanghai
	UtcOffsetMinutes               *int    `json:"utcOffsetMinutes,omitempty"` // 兜底偏移（分钟），如 +480
}

// Value: 告诉数据库驱动，保存时把结构体变成 JSON 字符串
func (c UserConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan: 告诉数据库驱动，读取时把 JSON 字符串变回结构体
func (c *UserConfig) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		if str, ok := value.(string); ok {
			bytes = []byte(str)
		} else {
			return errors.New("failed to unmarshal JSONB value: invalid type")
		}
	}
	return json.Unmarshal(bytes, c)
}

type User struct {
	ID                string            `gorm:"primaryKey" json:"id"`
	Email             string            `gorm:"uniqueIndex;size:100" json:"email"`
	Username          string            `gorm:"uniqueIndex;size:100" json:"username"`
	Password          string            `gorm:"size:255" json:"-"`
	NotificationEmail *string           `gorm:"size:100" json:"notificationEmail"`
	Schedules         []Schedule        `json:"schedules" gorm:"foreignKey:UserID"`
	Conversations     []Conversation    `json:"conversations" gorm:"foreignKey:UserID"`
	WebhookConfigs    []WebhookConfig   `json:"webhookConfigs" gorm:"foreignKey:UserID"`
	NotificationLogs  []NotificationLog `json:"notificationLogs" gorm:"foreignKey:UserID"`
	CreatedAt         time.Time         `json:"createdAt"`
	UpdatedAt         time.Time         `json:"updatedAt"`
	DeletedAt         gorm.DeletedAt    `gorm:"index" json:"-"`
	Config            UserConfig        `gorm:"serializer:json" json:"config"`
}

func (u *User) SetPassword(password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashed)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return false
	}
	return true
}
