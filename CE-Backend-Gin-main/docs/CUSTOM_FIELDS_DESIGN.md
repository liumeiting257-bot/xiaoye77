# 自定义字段功能设计方案

## 方案对比

### 方案 1：JSON 字段 (推荐 - 灵活快速)

**优点：**
- ✅ 实现最快，零数据库迁移
- ✅ 完全灵活，不受字段数量限制
- ✅ 支持嵌套结构
- ✅ PostgreSQL 原生支持 JSONB 和索引

**缺点：**
- ❌ 无法直接在 SQL 中过滤自定义字段（需要 JSON 查询）
- ❌ 类型不强制，容易出错
- ❌ 性能略低于原生字段

**实现步骤：**

```go
// 1. 修改 Schedule 模型，添加 JSON 字段
type Schedule struct {
    // ... 现有字段 ...
    CustomFields map[string]interface{} `json:"customFields" gorm:"type:jsonb"` // PostgreSQL JSONB
}

// 2. 修改 ScheduleRequest，添加自定义字段
type ScheduleRequest struct {
    // ... 现有字段 ...
    CustomFields map[string]interface{} `json:"customFields"`
}

// 3. 在 CreateSchedule/UpdateSchedule 中处理
schedule.CustomFields = params.CustomFields

// 4. 数据库迁移
ALTER TABLE schedules ADD COLUMN custom_fields jsonb DEFAULT '{}';
CREATE INDEX idx_schedule_custom_fields ON schedules USING GIN (custom_fields);
```

**查询示例：**
```sql
-- 查询 customFields 中包含特定字段的记录
SELECT * FROM schedules WHERE custom_fields->>'color' = 'red';
SELECT * FROM schedules WHERE custom_fields->'priority' @> '5';
```

---

### 方案 2：专用动态表 (规范强大)

**优点：**
- ✅ 可以定义字段类型（整数、文本、日期等）
- ✅ 支持字段验证规则
- ✅ 支持权限控制
- ✅ 易于搜索和过滤
- ✅ 数据完整性强

**缺点：**
- ❌ 实现复杂，需要多个表
- ❌ 查询性能可能较低（多 JOIN）
- ❌ 需要完整的数据库迁移

**表结构：**

```sql
-- 自定义字段定义表
CREATE TABLE schedule_field_definitions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    field_name VARCHAR(255) NOT NULL,
    field_type VARCHAR(50), -- "text", "number", "date", "boolean", "select"
    is_required BOOLEAN DEFAULT false,
    default_value TEXT,
    validation_rules JSONB,
    position INT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    UNIQUE(user_id, field_name)
);

-- 自定义字段值表
CREATE TABLE schedule_custom_field_values (
    id UUID PRIMARY KEY,
    schedule_id UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    field_id UUID NOT NULL REFERENCES schedule_field_definitions(id),
    value TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

---

## 推荐实现方案（使用 方案 1 + 增强验证）

### 第一步：修改数据库

```go
// database/migrations.go 或在 database/db.go 中
type schedulesMigration struct{}

func (m schedulesMigration) Up() error {
    return database.DB.Exec(`
        ALTER TABLE schedules 
        ADD COLUMN IF NOT EXISTS custom_fields jsonb DEFAULT '{}';
        
        CREATE INDEX IF NOT EXISTS idx_schedule_custom_fields 
        ON schedules USING GIN (custom_fields);
    `).Error
}
```

### 第二步：修改模型

```go
// models/schedule.go
type Schedule struct {
    // ... 现有字段 ...
    CustomFields map[string]interface{} `json:"customFields" gorm:"type:jsonb;default:'{}'"`
}
```

### 第三步：扩展 ScheduleRequest

```go
// services/schedule_service.go
type ScheduleRequest struct {
    // ... 现有字段 ...
    CustomFields map[string]interface{} `json:"customFields"`
}

// 新增：验证自定义字段
func (s *ScheduleService) ValidateCustomFields(customFields map[string]interface{}) error {
    // 1. 检查字段数量限制（比如最多 50 个字段）
    if len(customFields) > 50 {
        return fmt.Errorf("too many custom fields, max 50 allowed")
    }
    
    // 2. 检查字段名长度（比如最多 100 字符）
    for key, value := range customFields {
        if len(key) > 100 {
            return fmt.Errorf("field name too long: %s", key)
        }
        
        // 3. 检查值的大小（比如单个值不超过 1MB）
        if valueStr, ok := value.(string); ok {
            if len(valueStr) > 1000000 {
                return fmt.Errorf("field value too large: %s", key)
            }
        }
    }
    
    return nil
}
```

### 第四步：在 CreateSchedule 和 UpdateSchedule 中集成

```go
// CreateSchedule 中添加验证
if params.CustomFields != nil {
    if err := s.ValidateCustomFields(params.CustomFields); err != nil {
        return "", err
    }
}
schedule.CustomFields = params.CustomFields

// UpdateSchedule 中添加合并逻辑（保留已有字段）
if params.CustomFields != nil {
    if err := s.ValidateCustomFields(params.CustomFields); err != nil {
        return "", err
    }
    // 合并：新字段覆盖旧字段
    for key, value := range params.CustomFields {
        schedule.CustomFields[key] = value
    }
}
```

### 第五步：创建查询辅助方法

```go
// GetSchedulesByCustomField - 按自定义字段查询
func (s *ScheduleService) GetSchedulesByCustomField(userID, fieldName string, fieldValue interface{}) (string, error) {
    var schedules []models.Schedule
    
    query := database.DB.Where("user_id = ?", userID)
    
    // PostgreSQL JSONB 查询
    query = query.Where("custom_fields->? = ?", fieldName, fieldValue)
    
    if err := query.Find(&schedules).Error; err != nil {
        return "", err
    }
    
    result, _ := json.Marshal(schedules)
    return string(result), nil
}

// MergeCustomFields - 合并自定义字段（可选删除字段）
func (s *ScheduleService) MergeCustomFields(scheduleID, userID string, updates map[string]interface{}) error {
    var schedule models.Schedule
    if err := database.DB.Where("id = ? AND user_id = ?", scheduleID, userID).First(&schedule).Error; err != nil {
        return err
    }
    
    if schedule.CustomFields == nil {
        schedule.CustomFields = make(map[string]interface{})
    }
    
    // 支持删除字段：值为 nil 时删除
    for key, value := range updates {
        if value == nil {
            delete(schedule.CustomFields, key)
        } else {
            schedule.CustomFields[key] = value
        }
    }
    
    return database.DB.Save(&schedule).Error
}
```

### 第六步：更新 Handler

```go
// handlers/schedule.go 中添加新端点
func GetSchedulesByCustomField(c *gin.Context) {
    userID, _ := c.Get("userId")
    fieldName := c.Query("fieldName")
    fieldValue := c.Query("fieldValue")
    
    service := services.GetScheduleService()
    result, err := service.GetSchedulesByCustomField(userID.(string), fieldName, fieldValue)
    
    if err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{"data": result})
}
```

---

## 数据示例

### 创建日程（带自定义字段）

```json
POST /schedules
{
    "title": "团队会议",
    "startTime": "2025-12-06T14:00:00Z",
    "priority": "high",
    "customFields": {
        "color": "red",
        "attachmentCount": 3,
        "tags": ["important", "quarterly"],
        "departmentId": "dept-123",
        "estimatedMinutes": 60,
        "isBillable": true
    }
}
```

### 返回数据

```json
{
    "id": "sched-123",
    "title": "团队会议",
    "startTime": "2025-12-06T14:00:00Z",
    "priority": "high",
    "customFields": {
        "color": "red",
        "attachmentCount": 3,
        "tags": ["important", "quarterly"],
        "departmentId": "dept-123",
        "estimatedMinutes": 60,
        "isBillable": true
    }
}
```

### 部分更新（合并字段）

```json
PATCH /schedules/sched-123
{
    "customFields": {
        "color": "blue",           // 更新现有字段
        "priority": "medium",      // 新增字段
        "attachmentCount": null    // 删除字段（值为 null）
    }
}
```

---

## 高级功能

### 1. 字段验证规则

```go
type CustomFieldSchema struct {
    FieldName    string        `json:"fieldName"`
    FieldType    string        `json:"fieldType"`     // "text", "number", "date", "array"
    IsRequired   bool          `json:"isRequired"`
    MaxLength    *int          `json:"maxLength"`
    MinValue     *float64      `json:"minValue"`
    MaxValue     *float64      `json:"maxValue"`
    AllowedValues []string     `json:"allowedValues"` // 枚举值
}

func ValidateBySchema(value interface{}, schema CustomFieldSchema) error {
    switch schema.FieldType {
    case "text":
        str, ok := value.(string)
        if !ok {
            return fmt.Errorf("expected string")
        }
        if schema.MaxLength != nil && len(str) > *schema.MaxLength {
            return fmt.Errorf("text too long")
        }
    case "number":
        num, ok := value.(float64)
        if !ok {
            return fmt.Errorf("expected number")
        }
        if schema.MinValue != nil && num < *schema.MinValue {
            return fmt.Errorf("number too small")
        }
        if schema.MaxValue != nil && num > *schema.MaxValue {
            return fmt.Errorf("number too large")
        }
    }
    return nil
}
```

### 2. 批量更新自定义字段

```go
func (s *ScheduleService) BatchUpdateCustomFields(scheduleIDs []string, userID string, updates map[string]interface{}) error {
    return database.DB.Model(&models.Schedule{}).
        Where("id IN ? AND user_id = ?", scheduleIDs, userID).
        Update("custom_fields", gorm.Expr("jsonb_set(custom_fields, ?, ?)", updates)).
        Error
}
```

### 3. 自定义字段加密（敏感数据）

```go
func EncryptCustomField(fieldName string, value string) (string, error) {
    // 使用 AES 加密
    encrypted, err := encrypt(value)
    return encrypted, err
}

func DecryptCustomField(fieldName string, encrypted string) (string, error) {
    return decrypt(encrypted)
}
```

---

## 总结

| 方面 | 方案 1 (JSON) | 方案 2 (专用表) |
|------|-------------|--------------|
| 实现难度 | 低 | 高 |
| 灵活性 | 高 | 中 |
| 查询性能 | 中 | 低 |
| 字段数量限制 | 无 | 取决于表设计 |
| 类型强制 | 无 | 有 |
| 推荐场景 | 中小规模、字段变化频繁 | 企业级、字段相对固定 |

**建议：** 先使用方案 1（JSON），后续如果需要更强的类型检查和权限控制，再迁移到方案 2。
