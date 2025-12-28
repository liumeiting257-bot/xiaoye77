package handlers

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"

	"saas-backend-gin/database"
	"saas-backend-gin/models"
	"saas-backend-gin/services"
	"saas-backend-gin/utils"
)

type ConversationHandler struct{}

func NewConversationHandler() *ConversationHandler {
	return &ConversationHandler{}
}

// CreateConversation 创建对话
// @Summary 创建对话
// @Description 创建新对话
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param conversation body object true "对话信息"
// @Success 201 {object} models.Conversation
// @Failure 400 {object} object
// @Router /conversations [post]
func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req struct {
		Title string `json:"title"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetConversationService()
	conversation, err := svc.CreateConversation(userID.(string), services.CreateConversationRequest{
		Title: req.Title,
	})

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建对话失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.Created(c, conversation)
}

// GetConversations 获取对话列表
// @Summary 获取对话列表
// @Description 获取当前用户的对话列表
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {array} models.Conversation
// @Router /conversations [get]
func (h *ConversationHandler) GetConversations(c *gin.Context) {
	userID, _ := c.Get("user_id")

	svc := services.GetConversationService()
	conversations, err := svc.GetConversations(userID.(string))

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取对话列表失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, conversations)
}

// SearchConversations 搜索对话
// @Summary 搜索对话
// @Description 根据标题关键词搜索对话
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param q query string true "搜索关键词"
// @Success 200 {array} models.Conversation
// @Router /conversations/search [get]
func (h *ConversationHandler) SearchConversations(c *gin.Context) {
	userID, _ := c.Get("user_id")
	keyword := c.Query("q")

	if keyword == "" {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "搜索关键词不能为空")
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetConversationService()
	conversations, err := svc.SearchConversations(userID.(string), keyword)

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "搜索对话失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, conversations)
}

// GetConversationByID 获取单个对话
// @Summary 获取对话详情
// @Description 根据ID获取对话详情
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "对话ID"
// @Success 200 {object} models.Conversation
// @Failure 404 {object} object
// @Router /conversations/{id} [get]
func (h *ConversationHandler) GetConversationByID(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	svc := services.GetConversationService()
	conversation, err := svc.GetConversationByID(id, userID.(string))

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "对话不存在或无权访问")
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, conversation)
}

// GenerateTitle 生成对话标题
// @Summary 生成对话标题
// @Description 根据内容使用AI生成简短标题
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body object true "内容"
// @Success 200 {object} object{title=string}
// @Failure 400 {object} object
// @Router /conversations/generate-title [post]
func (h *ConversationHandler) GenerateTitle(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	llmService := services.GetLLMService()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	title, err := llmService.GenerateTitleFromContent(ctx, req.Content)
	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInternalServer, "生成标题失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"title": title})
}

// AddMessage 添加消息到对话
// @Summary 添加消息
// @Description 向指定对话添加新消息，并获取AI回复
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "对话ID"
// @Param message body object true "消息内容"
// @Success 201 {object} models.Message
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /conversations/{id}/messages [post]
func (h *ConversationHandler) AddMessage(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID := c.Param("id")

	// 验证对话存在且属于用户
	var conversation models.Conversation
	if err := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "对话不存在或无权访问")
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	var req struct {
		Role        string  `json:"role" binding:"required"`
		Content     string  `json:"content" binding:"required"`
		Attachments *string `json:"attachments"`
		Metadata    *string `json:"metadata"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	// 1. 保存用户消息
	userMessage := models.Message{
		ID:             uuid.New().String(),
		Role:           req.Role,
		Content:        req.Content,
		Attachments:    req.Attachments,
		Metadata:       req.Metadata,
		ConversationID: conversationID,
	}

	if err := database.DB.Create(&userMessage).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "创建消息失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 2. 获取历史消息构建上下文
	var history []models.Message
	if err := database.DB.Where("conversation_id = ?", conversationID).Order("created_at asc").Find(&history).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "获取对话历史失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 3. 转换为 LangChain 格式，添加系统提示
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

	llmMessages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
	}
	for _, msg := range history {
		role := llms.ChatMessageTypeHuman
		if msg.Role == "assistant" || msg.Role == "ai" {
			role = llms.ChatMessageTypeAI
		} else if msg.Role == "system" {
			role = llms.ChatMessageTypeSystem
		}
		llmMessages = append(llmMessages, llms.TextParts(role, msg.Content))
	}

	// 4. 调用 ConversationService 处理 AI 对话和工具调用
	conversationService := services.GetConversationService()

	// Use a context with a timeout that is independent of the request context
	// This prevents "request cancelled" errors if the client disconnects or times out prematurely
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// 获取工具定义和初始消息列表
	tools := conversationService.BuildToolDefinitions()
	llmService := services.GetLLMService()

	// 循环处理工具调用，最多5次交互
	maxTurns := 5
	var aiResponseContent string
	var toolCalls []services.ToolCall
	var err error

	for i := 0; i < maxTurns; i++ {
		aiResponseContent, toolCalls, err = llmService.GenerateResponseWithTools(ctx, llmMessages, tools)
		if err != nil {
			log.Printf("Error generating response in turn %d: %v", i, err)
			errResp := utils.NewErrorResponse(utils.ErrInternalServer, "AI回复生成失败", err.Error())
			utils.ErrorFrom(c, errResp)
			return
		}

		log.Printf("Turn %d - LLM Response Content: %s", i, aiResponseContent)
		log.Printf("Turn %d - Tool Calls: %+v", i, toolCalls)

		if len(toolCalls) == 0 {
			break
		}

		// 构建 Assistant 消消息（包含文本和工具调用）
		var parts []llms.ContentPart
		if aiResponseContent != "" {
			parts = append(parts, llms.TextContent{Text: aiResponseContent})
		}
		for _, tc := range toolCalls {
			parts = append(parts, llms.ToolCall{
				ID:   tc.ID,
				Type: "function",
				FunctionCall: &llms.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
		llmMessages = append(llmMessages, llms.MessageContent{
			Role:  llms.ChatMessageTypeAI,
			Parts: parts,
		})

		// 执行工具并添加结果到历史
		for _, toolCall := range toolCalls {
			toolResult, err := conversationService.ExecuteTool(ctx, toolCall, userID.(string))
			if err != nil {
				log.Printf("Tool execution error: %v", err)
				toolResult = "Error executing tool: " + err.Error()
			}
			log.Printf("Tool Result: %s", toolResult)

			llmMessages = append(llmMessages, llms.MessageContent{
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
	}

	// 确保有响应
	if aiResponseContent == "" {
		aiResponseContent = "我理解了你的消息，但似乎没有生成具体的回复。"
	}

	// 5. 保存 AI 回复
	aiMessage := models.Message{
		ID:             uuid.New().String(),
		Role:           "assistant",
		Content:        aiResponseContent,
		ConversationID: conversationID,
	}

	if err := database.DB.Create(&aiMessage).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrDatabaseError, "保存AI回复失败", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// 更新对话的统计信息
	database.DB.Model(&conversation).Update("message_count", conversation.MessageCount+2)
	database.DB.Model(&conversation).Update("last_message_at", aiMessage.CreatedAt)

	utils.Created(c, aiMessage)
}

// UpdateConversationTitle 更新对话标题
// @Summary 更新对话标题
// @Description 更新指定对话的标题
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "对话ID"
// @Param title body object true "标题信息"
// @Success 200 {object} models.Conversation
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Router /conversations/{id}/title [put]
func (h *ConversationHandler) UpdateConversationTitle(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var req struct {
		Title string `json:"title" binding:"required,min=1,max=100"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		utils.ErrorFrom(c, errResp)
		return
	}

	// Trim whitespace and validate
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "标题不能为空")
		utils.ErrorFrom(c, errResp)
		return
	}

	svc := services.GetConversationService()
	conversation, err := svc.UpdateConversationTitle(id, userID.(string), services.UpdateConversationTitleRequest{
		Title: title,
	})

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "对话不存在或无权访问")
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, conversation)
}

// DeleteConversation 删除对话
// @Summary 删除对话
// @Description 删除指定对话及其所有消息
// @Tags conversation
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "对话ID"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /conversations/{id} [delete]
func (h *ConversationHandler) DeleteConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	svc := services.GetConversationService()
	err := svc.DeleteConversation(id, userID.(string))

	if err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "对话不存在或无权访问")
		utils.ErrorFrom(c, errResp)
		return
	}

	utils.OK(c, gin.H{"deleted": true})
}

// AddMessageStream 添加消息到对话（流式响应）
// @Summary 添加消息（流式）
// @Description 向指定对话添加新消息，并通过 SSE 流式获取AI回复
// @Tags conversation
// @Accept json
// @Produce text/event-stream
// @Security Bearer
// @Param id path string true "对话ID"
// @Param message body object true "消息内容"
// @Success 200 {string} string "SSE stream"
// @Failure 400 {object} object
// @Failure 404 {object} object
// @Failure 500 {object} object
// @Router /conversations/{id}/messages/stream [post]
func (h *ConversationHandler) AddMessageStream(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID := c.Param("id")

	// 验证对话存在且属于用户
	var conversation models.Conversation
	if err := database.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		errResp := utils.NewErrorResponse(utils.ErrResourceNotFound, "对话不存在或无权访问")
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	var req struct {
		Role        string  `json:"role" binding:"required"`
		Content     string  `json:"content" binding:"required"`
		Attachments *string `json:"attachments"`
		Metadata    *string `json:"metadata"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		errResp := utils.NewErrorResponse(utils.ErrInvalidInput, "请求参数无效", err.Error())
		c.JSON(errResp.GetHTTPStatus(), errResp)
		return
	}

	// 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 1. 保存用户消息
	userMessage := models.Message{
		ID:             uuid.New().String(),
		Role:           req.Role,
		Content:        req.Content,
		Attachments:    req.Attachments,
		Metadata:       req.Metadata,
		ConversationID: conversationID,
	}

	if err := database.DB.Create(&userMessage).Error; err != nil {
		c.SSEvent("error", gin.H{"message": "创建消息失败", "detail": err.Error()})
		c.Writer.Flush()
		return
	}

	// 发送用户消息确认
	c.SSEvent("user_message", userMessage)
	c.Writer.Flush()

	// 2. 获取历史消息构建上下文
	var history []models.Message
	if err := database.DB.Where("conversation_id = ?", conversationID).Order("created_at asc").Find(&history).Error; err != nil {
		c.SSEvent("error", gin.H{"message": "获取对话历史失败", "detail": err.Error()})
		c.Writer.Flush()
		return
	}

	// 3. 转换为 LangChain 格式，优化系统提示词
	systemPrompt := `You are a helpful scheduling assistant. You MUST call tools to complete user requests.

When user wants to CREATE a new schedule:
1. ALWAYS call parse_schedule tool FIRST to extract structured data
2. After parsing, the system will show the structured data to user for confirmation
3. Do NOT call create_schedule automatically - wait for user confirmation

When user wants to UPDATE or DELETE a schedule:
1. Call get_schedules first to find the correct ID
2. Then perform the action

When user asks about time or schedule queries:
1. IMMEDIATELY call get_current_time or get_schedules tools
2. Do NOT just say "let me check" - actually call the tools

IMPORTANT: Always call the appropriate tool in your FIRST response. Never respond without calling tools when they are needed.

Never guess schedule IDs. Be natural and friendly.`

	llmMessages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
	}
	for _, msg := range history {
		role := llms.ChatMessageTypeHuman
		if msg.Role == "assistant" || msg.Role == "ai" {
			role = llms.ChatMessageTypeAI
		} else if msg.Role == "system" {
			role = llms.ChatMessageTypeSystem
		}
		llmMessages = append(llmMessages, llms.TextParts(role, msg.Content))
	}

	// 4. 调用 LLM 服务
	llmService := services.GetLLMService()
	conversationService := services.GetConversationService()
	tools := conversationService.BuildToolDefinitions()

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	// 循环处理工具调用
	maxTurns := 5
	var aiResponseContent string
	var toolCalls []services.ToolCall
	var err error

	// Create a ticker for keepalive to prevent timeout
	keepAliveTicker := time.NewTicker(3 * time.Second)
	defer keepAliveTicker.Stop()

	// Channel to signal completion
	done := make(chan struct{})

	// Send keepalive comments to prevent client timeout
	go func() {
		for {
			select {
			case <-keepAliveTicker.C:
				// Send SSE comment to keep connection alive
				if _, err := c.Writer.Write([]byte(": ping\n\n")); err != nil {
					return
				}
				c.Writer.Flush()
			case <-done:
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	for i := 0; i < maxTurns; i++ {
		// 发送处理进度
		c.SSEvent("progress", gin.H{"turn": i + 1, "message": "正在思考..."})
		c.Writer.Flush()

		// Use streaming LLM call with tools
		aiResponseContent, toolCalls, err = llmService.GenerateResponseWithToolsStream(ctx, llmMessages, tools, func(chunk string) error {
			// Stream each chunk to frontend
			c.SSEvent("content", gin.H{"chunk": chunk})
			c.Writer.Flush()
			return nil
		})
		if err != nil {
			log.Printf("Error generating response in turn %d: %v", i, err)
			c.SSEvent("error", gin.H{"message": "AI回复生成失败", "detail": err.Error()})
			c.Writer.Flush()
			return
		}

		// Log response
		if len(toolCalls) == 0 {
			log.Printf("Turn %d - LLM Response Content: %s", i, aiResponseContent)

			// 如果是第一轮且LLM表达了意图但没有调用工具,强制执行工具调用
			if i == 0 && aiResponseContent != "" {
				// 检测是否需要调用工具
				needsTool := false
				var forcedToolCall services.ToolCall

				content := strings.ToLower(aiResponseContent)
				if strings.Contains(content, "当前时间") || strings.Contains(content, "现在时间") ||
					strings.Contains(content, "获取时间") || strings.Contains(content, "查看时间") {
					needsTool = true
					forcedToolCall = services.ToolCall{
						ID:   "forced_" + uuid.New().String()[:8],
						Type: "function",
						Function: services.ToolFunction{
							Name:      "get_current_time",
							Arguments: "{}",
						},
					}
					log.Printf("Detected time query intent, forcing get_current_time call")
				} else if strings.Contains(content, "查看") && (strings.Contains(content, "日程") ||
					strings.Contains(content, "安排") || strings.Contains(content, "行程")) {
					needsTool = true
					forcedToolCall = services.ToolCall{
						ID:   "forced_" + uuid.New().String()[:8],
						Type: "function",
						Function: services.ToolFunction{
							Name:      "get_schedules",
							Arguments: `{"limit":10}`,
						},
					}
					log.Printf("Detected schedule query intent, forcing get_schedules call")
				}

				if needsTool {
					// 添加AI消息到历史
					llmMessages = append(llmMessages, llms.MessageContent{
						Role: llms.ChatMessageTypeAI,
						Parts: []llms.ContentPart{
							llms.TextContent{Text: aiResponseContent},
							llms.ToolCall{
								ID:   forcedToolCall.ID,
								Type: "function",
								FunctionCall: &llms.FunctionCall{
									Name:      forcedToolCall.Function.Name,
									Arguments: forcedToolCall.Function.Arguments,
								},
							},
						},
					})

					// 执行强制的工具调用
					toolResult, err := conversationService.ExecuteTool(ctx, forcedToolCall, userID.(string))
					if err != nil {
						log.Printf("Forced tool execution error: %v", err)
						toolResult = "Error: " + err.Error()
					}
					log.Printf("Forced Tool Result: %s", toolResult)

					// 发送工具调用和结果
					c.SSEvent("tool_call", gin.H{
						"tool": forcedToolCall.Function.Name,
						"args": forcedToolCall.Function.Arguments,
					})
					c.Writer.Flush()

					c.SSEvent("tool_result", gin.H{
						"tool":   forcedToolCall.Function.Name,
						"result": toolResult,
					})
					c.Writer.Flush()

					// 添加工具结果到消息历史
					llmMessages = append(llmMessages, llms.MessageContent{
						Role: llms.ChatMessageTypeTool,
						Parts: []llms.ContentPart{
							llms.ToolCallResponse{
								ToolCallID: forcedToolCall.ID,
								Name:       forcedToolCall.Function.Name,
								Content:    toolResult,
							},
						},
					})

					// 继续下一轮,让LLM总结结果
					continue
				}
			}

			if aiResponseContent == "" {
				log.Printf("WARNING: Empty response from LLM with no tool calls")
			}
			break
		} else {
			log.Printf("Turn %d - Tool Calls: %+v", i, toolCalls)
		}

		// 构建 Assistant 消息
		var parts []llms.ContentPart
		if aiResponseContent != "" {
			parts = append(parts, llms.TextContent{Text: aiResponseContent})
		}
		for _, tc := range toolCalls {
			parts = append(parts, llms.ToolCall{
				ID:   tc.ID,
				Type: "function",
				FunctionCall: &llms.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
		llmMessages = append(llmMessages, llms.MessageContent{
			Role:  llms.ChatMessageTypeAI,
			Parts: parts,
		})

		// 发送工具调用信息
		for _, toolCall := range toolCalls {
			c.SSEvent("tool_call", gin.H{
				"tool": toolCall.Function.Name,
				"args": toolCall.Function.Arguments,
			})
			c.Writer.Flush()

			toolResult, err := conversationService.ExecuteTool(ctx, toolCall, userID.(string))
			if err != nil {
				log.Printf("Tool execution error: %v", err)
				toolResult = "Error executing tool: " + err.Error()
			}
			log.Printf("Tool Result: %s", toolResult)

			// 特殊处理 parse_schedule：发送结构化数据给前端
			if toolCall.Function.Name == "parse_schedule" && err == nil {
				var parsedData map[string]interface{}
				if jsonErr := json.Unmarshal([]byte(toolResult), &parsedData); jsonErr == nil {
					// 发送特殊事件：schedule_parsed
					c.SSEvent("schedule_parsed", parsedData)
					c.Writer.Flush()

					// 保存解析结果到 AI 消息的 metadata
					metadataJSON := toolResult
					aiMessage := models.Message{
						ID:             uuid.New().String(),
						Role:           "assistant",
						Content:        "我已经为您解析好日程信息，请确认是否创建。",
						ConversationID: conversationID,
						Metadata:       &metadataJSON,
					}

					if err := database.DB.Create(&aiMessage).Error; err != nil {
						c.SSEvent("error", gin.H{"message": "保存AI回复失败", "detail": err.Error()})
						c.Writer.Flush()
						return
					}

					// 更新对话统计
					database.DB.Model(&conversation).Update("message_count", conversation.MessageCount+2)
					database.DB.Model(&conversation).Update("last_message_at", aiMessage.CreatedAt)

					// 停止 keepalive
					close(done)
					keepAliveTicker.Stop()

					// 发送完成消息
					c.SSEvent("done", aiMessage)
					c.Writer.Flush()
					return
				}
			}

			// 发送工具执行结果
			c.SSEvent("tool_result", gin.H{
				"tool":   toolCall.Function.Name,
				"result": toolResult,
			})
			c.Writer.Flush()

			llmMessages = append(llmMessages, llms.MessageContent{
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
	}

	// 确保有响应
	if aiResponseContent == "" {
		aiResponseContent = "我理解了你的消息，但似乎没有生成具体的回复。"
	}

	// 5. 保存 AI 回复
	aiMessage := models.Message{
		ID:             uuid.New().String(),
		Role:           "assistant",
		Content:        aiResponseContent,
		ConversationID: conversationID,
	}

	if err := database.DB.Create(&aiMessage).Error; err != nil {
		c.SSEvent("error", gin.H{"message": "保存AI回复失败", "detail": err.Error()})
		c.Writer.Flush()
		return
	}

	// 更新对话统计
	database.DB.Model(&conversation).Update("message_count", conversation.MessageCount+2)
	database.DB.Model(&conversation).Update("last_message_at", aiMessage.CreatedAt)

	// Stop keepalive before sending final response
	close(done)
	keepAliveTicker.Stop()

	// 发送完成的 AI 消息
	c.SSEvent("done", aiMessage)
	c.Writer.Flush()
}
