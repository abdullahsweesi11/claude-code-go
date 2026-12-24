package client

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

var client openai.Client

var model string

type ToolExecutor func(context.Context, []openai.ChatCompletionMessageToolCallUnion) []openai.ChatCompletionMessageParamUnion

var toolSpecs []openai.ChatCompletionToolUnionParam
var executeTools ToolExecutor

func InitClient(specs []openai.ChatCompletionToolUnionParam, execTools ToolExecutor) {
	// CodeCrafters sets OPENROUTER_API_KEY and OPENROUTER_BASE_URL when it runs your tests.
	// To run your program locally, set OPENROUTER_API_KEY to your own OpenRouter key.
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("OPENROUTER_API_KEY is not set. CodeCrafters sets it when you run `codecrafters test` or `codecrafters submit`. To run your program directly, set it to your own OpenRouter key.")
	}

	client = openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	// CodeCrafters sets OPENROUTER_MODEL to anthropic/claude-haiku-4.5 when it runs your tests. Locally, you can set it to any model.
	model = os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "anthropic/claude-haiku-4.5"
	}

	toolSpecs = specs
	executeTools = execTools
}

func SendMessage(ctx context.Context, messages []openai.ChatCompletionMessageParamUnion) (*openai.ChatCompletion, error) {
	body := openai.ChatCompletionNewParams{
		Model:    model,
		Messages: messages,
		Tools:    toolSpecs,
	}

	return client.Chat.Completions.New(ctx,
		body,
	)
}

func Run(ctx context.Context, userPrompts, systemPrompts []string) error {
	var history = make([]openai.ChatCompletionMessageParamUnion, 0, 5)

	for _, p := range systemPrompts {
		history = append(history, openai.SystemMessage(p))
	}

	for _, p := range userPrompts {
		history = append(history, openai.UserMessage(p))
	}

	if _, err := AgentLoop(ctx, history); err != nil {
		return err
	}

	return nil
}

func AgentLoop(ctx context.Context, history []openai.ChatCompletionMessageParamUnion) (string, error) {
	for {
		// Drain LSP diagnostics
		if err := lsp.ReadDiagnostics(); err != nil {
			return "", err
		}

		appendDiagnosticsToLatestToolResult(history)

		resp, err := SendMessage(ctx, history)
		if err != nil {
			return "", err
		}
		if len(resp.Choices) == 0 {
			return "", errors.New("No choices in response")
		} else if len(resp.Choices) > 1 {
			return "", errors.New("Multiple (>1) choices in response")
		}

		assistantMsg := resp.Choices[0].Message
		history = append(history, assistantMsg.ToParam())

		if len(assistantMsg.ToolCalls) == 0 {
			fmt.Println(assistantMsg.Content)
			return assistantMsg.Content, nil
		}

		history = append(history, executeTools(ctx, assistantMsg.ToolCalls)...)
	}
}

func appendDiagnosticsToLatestToolResult(history []openai.ChatCompletionMessageParamUnion) {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].OfTool != nil {
			content := history[i].OfTool.Content.OfString.Value
			history[i].OfTool.Content.OfString = openai.String(lsp.AppendDiagnostics(content))
			return
		}
	}
}
