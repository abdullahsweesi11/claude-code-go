package main

import (
	"context"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

var client openai.Client

func InitClient() {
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
}

func callAPI(body openai.ChatCompletionNewParams) (resp *openai.ChatCompletion, err error) {
	resp, err = client.Chat.Completions.New(context.Background(),
		body,
	)
	return
}

func SendMessage(messages []openai.ChatCompletionMessageParamUnion) (*openai.ChatCompletion, error) {
	// CodeCrafters sets OPENROUTER_MODEL to anthropic/claude-haiku-4.5 when it runs your tests. Locally, you can set it to any model.
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "anthropic/claude-haiku-4.5"
	}

	body := openai.ChatCompletionNewParams{
		Model:    model,
		Messages: messages,
		Tools:    tools.GetToolSpec(),
	}

	return callAPI(body)
}
