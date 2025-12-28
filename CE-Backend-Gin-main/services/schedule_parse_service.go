package services

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
)

type ScheduleParseService struct {
	llmService *LLMService
}

var scheduleParseServiceInstance *ScheduleParseService

// ParsedSchedule represents the structured schedule data extracted from natural language
type ParsedSchedule struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	StartTime   string  `json:"startTime"` // ISO 8601 format with timezone
	EndTime     *string `json:"endTime,omitempty"`
	Location    *string `json:"location,omitempty"`
	Type        string  `json:"type"`     // 会议/任务/事件/提醒
	Priority    string  `json:"priority"` // low/medium/high/urgent
}

func GetScheduleParseService() *ScheduleParseService {
	if scheduleParseServiceInstance == nil {
		scheduleParseServiceInstance = &ScheduleParseService{
			llmService: GetLLMService(),
		}
	}
	return scheduleParseServiceInstance
}

// ParseSchedule extracts structured schedule data from natural language
func (s *ScheduleParseService) ParseSchedule(ctx context.Context, args string) (string, error) {
	var params struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", err
	}

	if s.llmService == nil || s.llmService.llm == nil {
		return "", nil
	}

	// Build extraction prompt
	currentTime := time.Now().Format("2006-01-02 15:04:05 Monday")
	prompt := `你是一个日程信息提取助手。请从以下文本中提取结构化的日程信息。

当前时间: ` + currentTime + `
时区: Asia/Shanghai (UTC+8)

提取规则:
1. **标题 (title)**: 必填，提取日程的主要内容
2. **开始时间 (startTime)**: 必填，使用 ISO 8601 格式（YYYY-MM-DDTHH:MM:SS+08:00）
   - 如果只提到日期，默认时间为 09:00
   - "明天"、"后天"等相对时间需要转换为具体日期
   - "下午3点" = 15:00
3. **结束时间 (endTime)**: 可选，如果提到持续时间或结束时间则填写
   - 如果没有明确说明，可以默认持续1小时
4. **地点 (location)**: 可选，提取会议室、地址等
5. **类型 (type)**: 必填，根据内容判断，可选值:
   - "meeting" - 开会、讨论、面谈等
   - "task" - 完成某事、提交某物等
   - "event" - 活动、演出、聚会等
	 - "{custom_type}" - 如果文本中明确提到其他类型，请使用该类型名称
6. **优先级 (priority)**: 必填，根据紧急程度判断:
   - "low" - 普通事项
   - "medium" - 一般重要
   - "high" - 重要事项
   - "urgent" - 紧急事项（"紧急"、"马上"、"立刻"等关键词）
7. **描述 (description)**: 可选，提取补充说明

输入文本:
` + params.Text + `

请直接返回 JSON 格式，不要任何额外说明文字:
{
  "title": "...",
  "description": "...",
  "startTime": "2025-11-30T15:00:00+08:00",
  "endTime": "2025-11-30T16:00:00+08:00",
  "location": "...",
  "type": "meeting",
  "priority": "medium"
}`

	// Call LLM for extraction
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, prompt),
	}

	completion, err := s.llmService.llm.GenerateContent(ctx, messages, llms.WithTemperature(0.3), llms.WithMaxTokens(500))
	if err != nil {
		return "", err
	}

	if len(completion.Choices) == 0 {
		return "", nil
	}

	responseText := completion.Choices[0].Content

	// Clean up response - remove markdown code blocks if present
	responseText = strings.TrimSpace(responseText)
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	// Validate JSON
	var parsed ParsedSchedule
	if err := json.Unmarshal([]byte(responseText), &parsed); err != nil {
		log.Printf("Failed to parse schedule JSON: %v\nResponse: %s", err, responseText)
		return "", err
	}

	// Return the parsed JSON
	return responseText, nil
}
