package models

import (
	"time"

	"gorm.io/gorm"
)

type Conversation struct {
	ID            string         `json:"id" gorm:"primaryKey"`
	Title         string         `json:"title" gorm:"default:新对话"`
	Summary       *string        `json:"summary" gorm:"type:text"`
	IsActive      bool           `json:"isActive" gorm:"default:true"`
	IsPinned      bool           `json:"isPinned" gorm:"default:false"`
	MessageCount  int            `json:"messageCount" gorm:"default:0"`
	LastMessageAt *time.Time     `json:"lastMessageAt"`
	UserID        string         `json:"userId"`
	User          User           `json:"-" gorm:"foreignKey:UserID"`
	Messages      []Message      `json:"messages" gorm:"foreignKey:ConversationID"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type Message struct {
	ID             string       `json:"id" gorm:"primaryKey"`
	Role           string       `json:"role"`
	Content        string       `json:"content" gorm:"type:text"`
	Attachments    *string      `json:"attachments" gorm:"type:json"`
	Metadata       *string      `json:"metadata" gorm:"type:json"`
	ConversationID string       `json:"conversationId"`
	Conversation   Conversation `json:"-" gorm:"foreignKey:ConversationID"`
	CreatedAt      time.Time    `json:"createdAt"`
}
