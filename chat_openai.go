package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

type ChatOpenAI struct {
	Ctx          context.Context
	ModelName    string                                   //模型名称
	SystemPrompt string                                   //系统提示词
	Tools        []mcp.Tool                               //工具列表
	RagContext   string                                   //外部知识库检索增强
	LLM          openai.Client                            //AI客户端
	Message      []openai.ChatCompletionMessageParamUnion //对话历史
}
type LLMOption func(*ChatOpenAI)

func WithSystemPrompt(prompt string) LLMOption {
	return func(c *ChatOpenAI) {
		c.SystemPrompt = prompt
	}
}
func WithRagContext(rag string) LLMOption {
	return func(c *ChatOpenAI) {
		c.RagContext = rag
	}
}
func WithTools(tool []mcp.Tool) LLMOption {
	return func(c *ChatOpenAI) {
		c.Tools = tool
	}
}
func NewChatOpenAI(ctx context.Context, modelName string, opts ...LLMOption) *ChatOpenAI {
	if modelName == "" {
		panic("modelName is empty")
	}
	var (
		apiKey  = os.Getenv("OPENAI_API_KEY")
		baseurl = os.Getenv("OPENAI_BASE_URL")
	)
	options := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}
	if baseurl != "" {
		options = append(options, option.WithBaseURL(baseurl))
	}
	cli := openai.NewClient(options...)
	llm := &ChatOpenAI{
		Ctx:       ctx,
		LLM:       cli,
		ModelName: modelName,
	}
	for _, opt := range opts {
		// 这里会调用上面的三个with函数完成对剩余字段的赋值
		opt(llm)
	}
	if llm.SystemPrompt != "" {
		llm.Message = append(llm.Message, openai.SystemMessage(llm.SystemPrompt))
	}
	if llm.RagContext != "" {
		llm.Message = append(llm.Message, openai.UserMessage(llm.RagContext))
	}
	fmt.Printf("Successfully Init NewChatOpenAI modelName: %s\n", llm.ModelName)
	return llm
}
func (c *ChatOpenAI) Chat(prompt string) (result string, toolCall []openai.ToolCallUnion, err error) {
	if prompt != "" {
		c.Message = append(c.Message, openai.UserMessage(prompt))
	}
	toolParams := c.McpTool2OpenAITool(c.Tools)
	stream := c.LLM.Chat.Completions.NewStreaming(c.Ctx, openai.ChatCompletionNewParams{
		Model:    c.ModelName,
		Messages: c.Message,
		Tools:    toolParams,
		Seed:     openai.Int(0),
	})
	result = ""
	finished := false
	acc := openai.ChatCompletionAccumulator{}
	for stream.Next() {
		chunk := stream.Current()
		acc.AddChunk(chunk)
		if content, ok := acc.JustFinishedContent(); ok {
			result = content
			finished = true
		}
		if tool, ok := acc.JustFinishedToolCall(); ok {
			toolCall = append(toolCall, openai.ToolCallUnion{
				ID: tool.ID,
				Function: openai.FunctionToolCallFunction{
					Name:      tool.Name,
					Arguments: tool.Arguments,
				},
			})
		}
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta.Content
			if !finished {
				result = result + delta
			}
		}
	}
	if stream.Err() != nil {
		panic(stream.Err())
	}
	return result, toolCall, nil
}
func (c *ChatOpenAI) McpTool2OpenAITool(mcptools []mcp.Tool) []openai.ChatCompletionToolUnionParam {
	openAITools := make([]openai.ChatCompletionToolUnionParam, 0, len(mcptools))
	for _, t := range mcptools {
		params := openai.FunctionParameters{
			"type":       t.InputSchema.Type,
			"properties": t.InputSchema.Properties,
			"required":   t.InputSchema.Required,
		}
		openAITools = append(openAITools, openai.ChatCompletionToolUnionParam{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        t.Name,
					Description: openai.String(t.Description),
					Parameters:  params,
				},
			},
		})
	}
	return openAITools
}
