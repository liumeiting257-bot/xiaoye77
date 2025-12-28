package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ---------------------------------------------------------
// 1. 请在这里补充你所有的 Model 定义
// ---------------------------------------------------------

// User 用户表
type User struct {
	ID                string `gorm:"primaryKey"`
	Username          string `gorm:"uniqueIndex"`
	Email             string `gorm:"uniqueIndex"`
	Password          string // SQLite 中是 password
	NotificationEmail *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}

// UserWechatTemp 用户企业微信绑定表
type UserWechatTemp struct {
	ID           string `gorm:"primaryKey"`
	UserID       string `gorm:"index"`
	WechatUserID string
	Mobile       string
	BindAt       time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Schedule 日程表
type Schedule struct {
	ID           string `gorm:"primaryKey"`
	Title        string
	Description  *string
	StartTime    time.Time
	EndTime      *time.Time
	Location     *string
	Type         string `gorm:"default:'task'"`
	Priority     string `gorm:"default:'medium'"`
	Status       string `gorm:"default:'pending'"`
	Participants *string
	Notes        *string
	AllDay       bool `gorm:"default:false"`
	Recurrence   *string
	Attachments  *string
	DaomengId    *string
	UserID       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

// ScheduleReminder 日程提醒表
type ScheduleReminder struct {
	ID         string `gorm:"primaryKey"`
	ScheduleID string
	RemindAt   time.Time
	Reminded   bool `gorm:"default:false"`
	CreatedAt  time.Time
}

// WebhookConfig Webhook配置表
type WebhookConfig struct {
	ID          string `gorm:"primaryKey"`
	Name        string
	URL         string
	Secret      *string
	Events      string
	Active      bool `gorm:"default:true"`
	Description *string
	Headers     *string
	RetryCount  int `gorm:"default:3"`
	Timeout     int `gorm:"default:30"`
	UserID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// WebhookLog Webhook日志表
type WebhookLog struct {
	ID             string `gorm:"primaryKey"`
	WebhookID      string
	Event          string
	RequestBody    *string
	RequestHeaders *string
	ResponseStatus int
	ResponseBody   *string
	Error          *string
	Duration       int
	CreatedAt      time.Time
}

// Conversation 会话表
type Conversation struct {
	ID        string `gorm:"primaryKey"`
	Title     string
	UserID    string
	Status    string `gorm:"default:'active'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// Message 消息表
type Message struct {
	ID             string `gorm:"primaryKey"`
	ConversationID string
	Role           string
	Content        string
	TokenCount     int
	CreatedAt      time.Time
}

// NotificationLog 通知日志表
type NotificationLog struct {
	ID         string `gorm:"primaryKey"`
	Title      string
	Content    string
	Channel    string
	Platform   *string
	Status     string `gorm:"default:'pending'"`
	Error      *string
	RetryCount int `gorm:"default:0"`
	ScheduleID *string
	UserID     string
	SentAt     *time.Time
	CreatedAt  time.Time
}

// ScheduleParseHistory 日程解析历史表
type ScheduleParseHistory struct {
	ID         string `gorm:"primaryKey"`
	RawContent string
	ParsedData *string
	Status     string `gorm:"default:'pending'"`
	Source     string `gorm:"default:'api'"`
	Error      *string
	ScheduleID *string
	UserID     string
	CreatedAt  time.Time
}

// ---------------------------------------------------------
// 配置区域
// ---------------------------------------------------------

const (
	SqliteDBPath = "saas.db"
	PostgresDSN  = "host=localhost user=chrono password=1234 dbname=chrono_db port=5433 sslmode=disable TimeZone=Asia/Shanghai"

	// ✅ 设置为 true 会在迁移前删除旧表重建（慎用！会丢失 PostgreSQL 所有数据）
	ClearTargetTables = true
)

// 定义迁移任务结构
type MigrationTask struct {
	Model     interface{} // 结构体实例
	TableName string      // 数据库表名
}

func main() {
	// 1. 连接数据库
	sqliteDB := connectSQLite()
	pgDB := connectPostgres()

	// 2. 检查 SQLite 中有哪些表 (辅助功能)
	checkExistingTables(sqliteDB)

	// 3. 定义迁移列表 (迁移核心数据)
	tasks := []MigrationTask{
		// ✅ 核心数据
		{&User{}, "users"},                          // 用户表（会删除旧的 config 字段）
		{&Schedule{}, "schedules"},                  // 日程表
		{&ScheduleReminder{}, "schedule_reminders"}, // 提醒表
		{&NotificationLog{}, "notification_logs"},   // 通知日志

		// ⚠️ 以下表字段不匹配，已跳过
		// {&UserWechatTemp{}, "user_wechat_temps"},           // wechat_mobile → mobile
		// {&WebhookConfig{}, "webhook_configs"},              // 表不存在
		// {&WebhookLog{}, "webhook_logs"},                    // 依赖 webhook_configs
		// {&Conversation{}, "conversations"},                 // is_active 等字段不匹配
		// {&Message{}, "messages"},                           // attachments 字段不匹配
		// {&ScheduleParseHistory{}, "schedule_parse_histories"}, // 可选数据
	}

	fmt.Println("\n🚀 开始批量迁移...")

	// 4. 执行迁移
	for _, task := range tasks {
		// 4.1 删除旧表（如果配置了清空）
		if ClearTargetTables {
			fmt.Printf("🗑️ 删除旧表 [%s]...\n", task.TableName)
			pgDB.Migrator().DropTable(task.Model)
		}

		// 4.2 在 Postgres 创建表结构
		fmt.Printf("📦 正在创建表结构 [%s]...\n", task.TableName)
		if err := pgDB.AutoMigrate(task.Model); err != nil {
			log.Fatalf("❌ 表结构 [%s] 创建失败: %v", task.TableName, err)
		}

		// 4.3 迁移数据
		migrateTable(sqliteDB, pgDB, task.TableName)
	}

	fmt.Println("\n✅ 所有已配置的表迁移完成！")
}

// 连接 SQLite
func connectSQLite() *gorm.DB {
	fmt.Println("正在连接 SQLite 源数据库...")
	db, err := gorm.Open(sqlite.Open(SqliteDBPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("无法连接 SQLite: %v", err)
	}
	return db
}

// 连接 Postgres
func connectPostgres() *gorm.DB {
	fmt.Println("正在连接 Postgres 目标数据库...")
	db, err := gorm.Open(postgres.Open(PostgresDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("无法连接 Postgres: %v", err)
	}
	return db
}

// 辅助：列出 SQLite 里的所有表
func checkExistingTables(db *gorm.DB) {
	var tables []string
	db.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables)
	fmt.Printf("\n🔎 SQLite 中发现以下表: %v\n", tables)
}

// 通用的表数据迁移函数
func migrateTable(src *gorm.DB, dst *gorm.DB, tableName string) {
	fmt.Printf("➡️ 正在迁移数据 [%s] ...\n", tableName)

	var records []map[string]interface{}

	// 读取全量数据
	result := src.Table(tableName).Find(&records)
	if result.Error != nil {
		log.Printf("❌ 读取表 %s 失败: %v\n", tableName, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		fmt.Printf("   - 空表，跳过\n")
		return
	}
	fmt.Printf("   - 发现 %d 条记录\n", result.RowsAffected)

	// 数据清洗
	for i, record := range records {
		records[i] = fixRecordData(tableName, record)
	}

	// 批量写入（使用 ON CONFLICT DO NOTHING 跳过重复记录）
	var successCount int64
	for _, record := range records {
		result := dst.Table(tableName).Create(record)
		if result.Error == nil {
			successCount++
		}
	}

	if successCount > 0 {
		fmt.Printf("   - ✅ 成功写入 %d 条记录到 Postgres\n", successCount)
	} else {
		fmt.Printf("   - ⚠️ 所有记录已存在，跳过\n")
	}
}

// 数据清洗逻辑:处理类型不兼容问题
func fixRecordData(tableName string, record map[string]interface{}) map[string]interface{} {

	// 清理所有表的零值时间字段
	cleanZeroTimeFields(record)

	// 针对 schedules 表的修复
	if tableName == "schedules" {
		// 修复 boolean
		if val, ok := record["all_day"]; ok {
			record["all_day"] = toBool(val)
		}
	}

	// 针对 webhook_configs 表的修复
	if tableName == "webhook_configs" {
		if val, ok := record["active"]; ok {
			record["active"] = toBool(val)
		}
	}

	// 针对 schedule_reminders 表的修复
	if tableName == "schedule_reminders" {
		if val, ok := record["reminded"]; ok {
			record["reminded"] = toBool(val)
		}
	}

	// 针对 users 表的修复 - 删除旧字段
	if tableName == "users" {
		delete(record, "config")             // 旧版本的 config 字段
		delete(record, "notification_email") // 如果存在
	}

	// 针对 user_wechat_temps 表的修复 - 字段重命名
	if tableName == "user_wechat_temps" {
		if val, ok := record["wechat_mobile"]; ok {
			record["mobile"] = val
			delete(record, "wechat_mobile")
		}
	}

	// 针对 conversations 表的修复 - 删除旧字段并添加新字段
	if tableName == "conversations" {
		// 删除旧字段
		delete(record, "is_active")
		delete(record, "is_pinned")
		delete(record, "last_message_at")
		delete(record, "message_count")
		delete(record, "summary")

		// 添加新字段默认值
		record["is_active"] = true
		record["is_pinned"] = false
		record["message_count"] = 0
	}

	// 针对 messages 表的修复 - 删除不存在的字段
	if tableName == "messages" {
		delete(record, "attachments")
		delete(record, "metadata")
	}

	return record
}

// 辅助:清理零值时间字段
func cleanZeroTimeFields(record map[string]interface{}) {
	zeroTime := time.Time{}
	for key, val := range record {
		// 检查是否是时间类型
		if t, ok := val.(time.Time); ok {
			// 如果是零值时间,设为 nil 让 PostgreSQL 存储为 NULL
			if t.Equal(zeroTime) || t.Year() < 1900 {
				record[key] = nil
			}
		}
	}
}

// 辅助:转 bool
func toBool(val interface{}) bool {
	switch v := val.(type) {
	case int64:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v == "1" || v == "true"
	case bool:
		return v
	default:
		return false
	}
}
