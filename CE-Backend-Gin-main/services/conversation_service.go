package services

import (
	"context"
	"log"
	"time"

	"saas-backend-gin/database"
	"saas-backend-gin/models"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
)

type ConversationService struct {
	llmService      *LLMService
	scheduleService *ScheduleService
	parseService    *ScheduleParseService
}

var conversationServiceInstance *ConversationService

func GetConversationService() *ConversationService {
	if conversationServiceInstance == nil {
		conversationServiceInstance = &ConversationService{
			llmService:      GetLLMService(),
			scheduleService: GetScheduleService(),
			parseService:    GetScheduleParseService(),
		}
	}
	return conversationServiceInstance
}

// BuildToolDefinitions returns the tool definitions for the conversation
func (s *ConversationService) BuildToolDefinitions() []llms.Tool {
	return []llms.Tool{
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "parse_schedule",
				Description: "Parse natural language text to extract structured schedule information. Use this FIRST when user wants to create a schedule.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"text": map[string]interface{}{
							"type":        "string",
							"description": "The natural language text describing the schedule",
						},
					},
					"required": []string{"text"},
				},
			},
		},
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "create_schedule",
				Description: "Create a new schedule for the user",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"title": map[string]interface{}{
							"type":        "string",
							"description": "The title of the schedule",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "The description of the schedule",
						},
						"startTime": map[string]interface{}{
							"type":        "string",
							"description": "The start time in ISO 8601 format (e.g., 2023-10-01T10:00:00Z)",
						},
						"endTime": map[string]interface{}{
							"type":        "string",
							"description": "The end time in ISO 8601 format (e.g., 2023-10-01T11:00:00Z)",
						},
						"location": map[string]interface{}{
							"type":        "string",
							"description": "The location of the schedule",
						},
						"type": map[string]interface{}{
							"type":        "string",
							"description": "The type of the schedule (e.g., meeting, task)",
						},
						"priority": map[string]interface{}{
							"type":        "string",
							"description": "The priority of the schedule (low, medium, high)",
						},
						"status": map[string]interface{}{
							"type":        "string",
							"description": "The status of the schedule (pending, confirmed)",
						},
						"remindBefore": map[string]interface{}{
							"type":        "integer",
							"description": "提前多少分钟提醒,默认15分钟",
						},
					},
					"required": []string{"title", "startTime"},
				},
			},
		},
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "update_schedule",
				Description: "Update an existing schedule",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "The ID of the schedule to update",
						},
						"title": map[string]interface{}{
							"type":        "string",
							"description": "The new title of the schedule",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "The new description of the schedule",
						},
						"startTime": map[string]interface{}{
							"type":        "string",
							"description": "The new start time in ISO 8601 format",
						},
						"endTime": map[string]interface{}{
							"type":        "string",
							"description": "The new end time in ISO 8601 format",
						},
						"location": map[string]interface{}{
							"type":        "string",
							"description": "The new location",
						},
						"type": map[string]interface{}{
							"type":        "string",
							"description": "The new type",
						},
						"priority": map[string]interface{}{
							"type":        "string",
							"description": "The new priority",
						},
						"status": map[string]interface{}{
							"type":        "string",
							"description": "The new status",
						},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "delete_schedule",
				Description: "Delete a schedule",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "The ID of the schedule to delete",
						},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "get_schedules",
				Description: "Get schedules for the user",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"startTime": map[string]interface{}{
							"type":        "string",
							"description": "The start time to filter schedules (ISO 8601)",
						},
						"endTime": map[string]interface{}{
							"type":        "string",
							"description": "The end time to filter schedules (ISO 8601)",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "The maximum number of schedules to return",
						},
						"title": map[string]interface{}{
							"type":        "string",
							"description": "Filter schedules by title (partial match)",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: &llms.FunctionDefinition{
				Name:        "get_current_time",
				Description: "Get the current time",
				Parameters: map[string]interface{}{
					"type":       "object",
					"properties": map[string]interface{}{},
				},
			},
		},
	}
}

// ExecuteTool executes a tool call and returns the result
func (s *ConversationService) ExecuteTool(ctx context.Context, toolCall ToolCall, userID string) (string, error) {
	switch toolCall.Function.Name {
	case "parse_schedule":
		return s.parseService.ParseSchedule(ctx, toolCall.Function.Arguments)
	case "create_schedule":
		return s.scheduleService.CreateSchedule(toolCall.Function.Arguments, userID)
	case "update_schedule":
		return s.scheduleService.UpdateSchedule(toolCall.Function.Arguments, userID)
	case "delete_schedule":
		return s.scheduleService.DeleteSchedule(toolCall.Function.Arguments, userID)
	case "get_schedules":
		return s.scheduleService.GetSchedules(toolCall.Function.Arguments, userID)
	case "get_current_time":
		return s.getCurrentTime()
	default:
		return "", nil
	}
}

// getCurrentTime returns the current time in RFC3339 format
func (s *ConversationService) getCurrentTime() (string, error) {
	return time.Now().Format(time.RFC3339), nil
}

// SaveMessage saves a message to the database
func (s *ConversationService) SaveMessage(role, content, conversationID string, attachments, metadata *string) (*models.Message, error) {
	message := models.Message{
		ID:             uuid.New().String(),
		Role:           role,
		Content:        content,
		ConversationID: conversationID,
		Attachments:    attachments,
		Metadata:       metadata,
	}

	if err := database.DB.Create(&message).Error; err != nil {
		return nil, err
	}

	return &message, nil
}

// GetConversationHistory retrieves the conversation history
func (s *ConversationService) GetConversationHistory(conversationID string) ([]models.Message, error) {
	var history []models.Message
	if err := database.DB.Where("conversation_id = ?", conversationID).Order("created_at asc").Find(&history).Error; err != nil {
		return nil, err
	}
	return history, nil
}

// BuildLLMMessages converts conversation history to LLM message format
func (s *ConversationService) BuildLLMMessages(history []models.Message) []llms.MessageContent {
	systemPrompt := `You are a helpful scheduling assistant.

When user wants to CREATE a new schedule:
1. ALWAYS call parse_schedule tool FIRST to extract structured data
2. After parsing, the system will show the structured data to user for confirmation
3. Do NOT call create_schedule automatically - wait for user confirmation

When user wants to UPDATE or DELETE a schedule:
1. Call get_schedules first to find the correct ID
2. Then perform the action

When user asks about time or schedule queries:
1. Use get_current_time or get_schedules as needed

Never guess schedule IDs. Always be natural and friendly.`

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
	}

	for _, msg := range history {
		role := llms.ChatMessageTypeHuman
		if msg.Role == "assistant" || msg.Role == "ai" {
			role = llms.ChatMessageTypeAI
		} else if msg.Role == "system" {
			role = llms.ChatMessageTypeSystem
		}
		messages = append(messages, llms.TextParts(role, msg.Content))
	}

	return messages
}

// UpdateConversationStats updates conversation statistics
func (s *ConversationService) UpdateConversationStats(conversationID string, messageCount int, lastMessageAt time.Time) error {
	return database.DB.Model(&models.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]interface{}{
			"message_count":   messageCount,
			"last_message_at": lastMessageAt,
		}).Error
}

// GetConversationByID retrieves a conversation
func (s *ConversationService) GetConversationByID(conversationID, userID string) (*models.Conversation, error) {
	var conversation models.Conversation
	if err := database.DB.Preload("Messages").Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return nil, err
	}
	return &conversation, nil
}

// ProcessToolCalls executes tool calls and returns results
func (s *ConversationService) ProcessToolCalls(ctx context.Context, toolCalls []ToolCall, userID string, messages *[]llms.MessageContent) error {
	for _, toolCall := range toolCalls {
		toolResult, err := s.ExecuteTool(ctx, toolCall, userID)
		if err != nil {
			log.Printf("Tool execution error: %v", err)
			toolResult = "Error executing tool: " + err.Error()
		}
		log.Printf("Tool Result: %s", toolResult)

		*messages = append(*messages, llms.MessageContent{
			Role: llms.ChatMessageTypeTool,
			Parts: []llms.ContentPart{
				llms.ToolCallResponse{
					ToolCallID: toolCall.ID,
					Name:       toolCall.Function.Name,
					Content:    toolResult,
				},
			},
		})
	}
	return nil
}

// CreateConversationRequest for creating conversation
type CreateConversationRequest struct {
	Title string
}

// CreateConversation creates a new conversation
func (s *ConversationService) CreateConversation(userID string, req CreateConversationRequest) (*models.Conversation, error) {
	// 验证用户是否存在
	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		log.Printf("User not found: %s, error: %v", userID, err)
		return nil, err
	}

	title := req.Title
	if title == "" {
		title = "新对话"
	}

	conversation := models.Conversation{
		ID:     uuid.New().String(),
		Title:  title,
		UserID: userID,
	}

	if err := database.DB.Create(&conversation).Error; err != nil {
		return nil, err
	}

	return &conversation, nil
}

// GetConversations retrieves all conversations for a user
func (s *ConversationService) GetConversations(userID string) ([]models.Conversation, error) {
	var conversations []models.Conversation
	if err := database.DB.Where("user_id = ?", userID).
		Preload("Messages").
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}
	return conversations, nil
}

// SearchConversations searches conversations by title
func (s *ConversationService) SearchConversations(userID string, keyword string) ([]models.Conversation, error) {
	var conversations []models.Conversation
	if err := database.DB.Where("user_id = ? AND title ILIKE ?", userID, "%"+keyword+"%").
		Preload("Messages").
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}
	return conversations, nil
}

// UpdateConversationTitleRequest for updating title
type UpdateConversationTitleRequest struct {
	Title string
}

// UpdateConversationTitle updates conversation title
func (s *ConversationService) UpdateConversationTitle(conversationID string, userID string, req UpdateConversationTitleRequest) (*models.Conversation, error) {
	var conversation models.Conversation
	if err := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return nil, err
	}

	conversation.Title = req.Title
	if err := database.DB.Save(&conversation).Error; err != nil {
		return nil, err
	}

	return &conversation, nil
}

// DeleteConversation deletes a conversation and all its messages
func (s *ConversationService) DeleteConversation(conversationID string, userID string) error {
	var conversation models.Conversation
	if err := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return err
	}

	if err := database.DB.Delete(&conversation).Error; err != nil {
		return err
	}

	return nil
}
