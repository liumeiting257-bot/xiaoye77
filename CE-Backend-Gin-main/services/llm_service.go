package services

import (
	"context"
	"encoding/json"
	"log"
	"regexp"
	"strings"

	"saas-backend-gin/config"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type LLMService struct {
	llm llms.Model
}

var llmServiceInstance *LLMService

// ToolCall represents a tool call from LLM
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// StreamCallback is a callback function for streaming responses
type StreamCallback func(chunk string) error

func GetLLMService() *LLMService {
	if llmServiceInstance == nil {
		llmServiceInstance = NewLLMService()
	}
	return llmServiceInstance
}

func NewLLMService() *LLMService {
	cfg := config.LoadConfig()

	// Check if API key is present, otherwise log warning
	if cfg.OpenAIAPIKey == "" {
		log.Println("Warning: OPENAI_API_KEY is not set. LLM features will not work.")
	}

	llm, err := openai.New(
		openai.WithToken(cfg.OpenAIAPIKey),
		openai.WithBaseURL(cfg.OpenAIBaseURL),
		openai.WithModel(cfg.OpenAIModel),
	)
	if err != nil {
		log.Printf("Failed to initialize OpenAI LLM: %v", err)
		return nil
	}
	return &LLMService{llm: llm}
}

// GenerateTitleFromContent 使用低价模型根据内容生成简短标题
func (s *LLMService) GenerateTitleFromContent(ctx context.Context, content string) (string, error) {
	if s.llm == nil {
		return "新对话", nil
	}

	cfg := config.LoadConfig()

	// 创建使用 simple model 的临时 LLM 实例
	simpleLLM, err := openai.New(
		openai.WithToken(cfg.OpenAIAPIKey),
		openai.WithBaseURL(cfg.OpenAIBaseURL),
		openai.WithModel(cfg.SimpleAnswerModel),
	)
	if err != nil {
		log.Printf("Failed to initialize simple model: %v", err)
		return "新对话", nil
	}

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, "你是一个标题生成助手。根据用户的消息内容，生成一个简短的标题（不超过20个字）。只返回标题文本，不要有任何额外说明或标点符号。"),
		llms.TextParts(llms.ChatMessageTypeHuman, "请为以下内容生成标题：\n\n"+content),
	}

	completion, err := simpleLLM.GenerateContent(ctx, messages, llms.WithTemperature(0.3))
	if err != nil {
		log.Printf("Failed to generate title: %v", err)
		return "新对话", nil
	}

	if len(completion.Choices) > 0 {
		title := strings.TrimSpace(completion.Choices[0].Content)

		// Remove surrounding quotes and brackets using regex
		re := regexp.MustCompile(`^["'《【]+|["'》】]+$`)
		title = re.ReplaceAllString(title, "")
		title = strings.TrimSpace(title)

		// Limit length
		runes := []rune(title)
		if len(runes) > 30 {
			title = string(runes[:30])
		}

		if title != "" {
			return title, nil
		}
	}

	return "新对话", nil
}

// GenerateResponse generates a text response from LLM without tools
func (s *LLMService) GenerateResponse(ctx context.Context, messages []llms.MessageContent) (string, error) {
	if s.llm == nil {
		return "LLM service is not available.", nil
	}

	completion, err := s.llm.GenerateContent(ctx, messages, llms.WithTemperature(0.7))
	if err != nil {
		return "", err
	}

	if len(completion.Choices) > 0 {
		return completion.Choices[0].Content, nil
	}
	return "", nil
}

// GenerateResponseWithTools generates response with tool support (non-streaming version)
func (s *LLMService) GenerateResponseWithTools(ctx context.Context, messages []llms.MessageContent, tools []llms.Tool) (string, []ToolCall, error) {
	if s.llm == nil {
		return "LLM service is not available.", nil, nil
	}

	completion, err := s.llm.GenerateContent(ctx, messages, llms.WithTools(tools), llms.WithTemperature(0.7))
	if err != nil {
		return "", nil, err
	}

	if len(completion.Choices) == 0 {
		return "", nil, nil
	}

	content := completion.Choices[0].Content
	var toolCalls []ToolCall

	if completion.Choices[0].ToolCalls != nil {
		for _, tc := range completion.Choices[0].ToolCalls {
			toolCalls = append(toolCalls, ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: ToolFunction{
					Name:      tc.FunctionCall.Name,
					Arguments: tc.FunctionCall.Arguments,
				},
			})
		}
	}

	return content, toolCalls, nil
}

// GenerateResponseWithToolsStream generates response with tool support and streams the content
func (s *LLMService) GenerateResponseWithToolsStream(ctx context.Context, messages []llms.MessageContent, tools []llms.Tool, onContent StreamCallback) (string, []ToolCall, error) {
	if s.llm == nil {
		return "LLM service is not available.", nil, nil
	}

	// Track accumulated tool call data per ID
	type accumulatedToolCall struct {
		id        string
		name      string
		arguments string
	}
	toolCallMap := make(map[string]*accumulatedToolCall)

	// Use streaming generation - don't accumulate in callback, let completion handle it
	var fullContent string
	var hasToolCalls bool

	completion, err := s.llm.GenerateContent(
		ctx,
		messages,
		llms.WithTools(tools),
		llms.WithTemperature(0.7),
	)
	if err != nil {
		return "", nil, err
	}

	if len(completion.Choices) == 0 {
		return "", nil, nil
	}

	// Extract content from completion
	fullContent = completion.Choices[0].Content
	log.Printf("LLM raw response - Content: %q, ToolCalls count: %d", fullContent, len(completion.Choices[0].ToolCalls))

	// Extract and consolidate tool calls
	var toolCalls []ToolCall
	hasToolCalls = len(completion.Choices[0].ToolCalls) > 0
	if len(completion.Choices[0].ToolCalls) > 0 {
		// Group tool calls by ID to handle potential duplicates/fragments
		for _, tc := range completion.Choices[0].ToolCalls {
			if existing, ok := toolCallMap[tc.ID]; ok {
				// Merge with existing - append arguments and use non-empty name
				if tc.FunctionCall.Name != "" {
					existing.name = tc.FunctionCall.Name
				}
				existing.arguments += tc.FunctionCall.Arguments
			} else {
				// New tool call
				toolCallMap[tc.ID] = &accumulatedToolCall{
					id:        tc.ID,
					name:      tc.FunctionCall.Name,
					arguments: tc.FunctionCall.Arguments,
				}
			}
		}

		// Convert accumulated tool calls to final format
		for _, acc := range toolCallMap {
			if acc.name != "" { // Only include tool calls with a valid name
				toolCalls = append(toolCalls, ToolCall{
					ID:   acc.id,
					Type: "function",
					Function: ToolFunction{
						Name:      acc.name,
						Arguments: acc.arguments,
					},
				})
			}
		}

		// Log accumulated tool calls for debugging
		if len(toolCalls) > 0 {
			toolCallsJSON, _ := json.Marshal(toolCalls)
			log.Printf("Accumulated Tool Calls: %s", string(toolCallsJSON))
		}
	}

	// Only stream content if there are NO tool calls
	// When there are tool calls, the response is just tool invocation metadata
	if !hasToolCalls && onContent != nil && fullContent != "" {
		// Stream the full content at once since we couldn't stream during generation
		onContent(fullContent)
	}

	return fullContent, toolCalls, nil
}
