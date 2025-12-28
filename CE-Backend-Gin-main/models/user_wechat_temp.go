package models

import (
	"time"
)

// UserWechatTemp 临时表：用户企业微信绑定关系（用于内测阶段推送通知）
// 正式推送渠道上线后可直接删除此表
type UserWechatTemp struct {
	UserID       string    `json:"userId" gorm:"primaryKey"`
	WechatUserID string    `json:"wechatUserId" gorm:"not null"` // 企业微信 UserID
	WechatMobile *string   `json:"wechatMobile"`                 // 备用：手机号
	CreatedAt    time.Time `json:"createdAt"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
}
