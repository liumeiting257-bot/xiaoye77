package database

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"saas-backend-gin/config"
	"saas-backend-gin/models"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	// 使用 PostgreSQL 驱动
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 获取底层 sql.DB 配置连接池（PostgreSQL 支持高并发）
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// PostgreSQL 连接池优化配置
	sqlDB.SetMaxOpenConns(25)                  // 最大打开连接数
	sqlDB.SetMaxIdleConns(10)                  // 最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Hour)        // 连接最大生命周期
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // 空闲连接最大生命周期

	if err := db.AutoMigrate(
		&models.User{},
		&models.UserWechatTemp{},
		&models.Schedule{},
		&models.ScheduleReminder{},
		&models.RecurrenceTemplate{},
		&models.WebhookConfig{},
		&models.WebhookLog{},
		&models.Conversation{},
		&models.Message{},
		&models.NotificationLog{},
		&models.ScheduleParseHistory{},
		&models.RefreshToken{},
		&models.DailyTask{},
		&models.DailyTaskLog{},
	); err != nil {
		return nil, err
	}
	DB = db
	return db, nil
}

func CloseDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
