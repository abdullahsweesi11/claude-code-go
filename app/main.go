package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
)

func run(ctx context.Context, prompt string) error {
	var history = make([]openai.ChatCompletionMessageParamUnion, 0, 5)

	history = append(history, openai.UserMessage(prompt))

	for {
		resp, err := SendMessage(ctx, history)
		if err != nil {
			return err
		}
		if len(resp.Choices) == 0 {
			return errors.New("No choices in response")
		} else if len(resp.Choices) > 1 {
			return errors.New("Multiple (>1) choices in response")
		}

		assistantMsg := resp.Choices[0].Message
		history = append(history, assistantMsg.ToParam())

		if len(assistantMsg.ToolCalls) == 0 {
			fmt.Println(assistantMsg.Content)
			break
		}

		history = append(history, tools.ExecuteToolCalls(assistantMsg.ToolCalls)...)
	}
	return nil
}

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		fmt.Fprint(os.Stderr, "error: missing prompt\n")
		os.Exit(1)
	}

	InitClient()

	ctx := context.Background()

	err := run(ctx, prompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
