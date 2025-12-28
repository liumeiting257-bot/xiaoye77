package models

import "time"

// RefreshToken stores hashed refresh token state for rotation and revocation.
type RefreshToken struct {
	ID          string     `gorm:"primaryKey;column:id"`
	UserID      string     `gorm:"column:user_id;index"`
	TokenHash   string     `gorm:"column:token_hash;uniqueIndex"`
	DeviceID    string     `gorm:"column:device_id;index"`
	UserAgent   string     `gorm:"column:user_agent"`
	IP          string     `gorm:"column:ip"`
	ExpiresAt   time.Time  `gorm:"column:expires_at;index"`
	RevokedAt   *time.Time `gorm:"column:revoked_at;index"`
	RotatedFrom *string    `gorm:"column:rotated_from"`
	RotatedTo   *string    `gorm:"column:rotated_to"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}
