package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
)

func run(ctx context.Context, userPrompts, systemPrompts []string) error {
	var history = make([]openai.ChatCompletionMessageParamUnion, 0, 5)

	for _, p := range systemPrompts {
		history = append(history, openai.SystemMessage(p))
	}

	for _, p := range userPrompts {
		history = append(history, openai.UserMessage(p))
	}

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

	var systemPrompts = make([]string, 0, 1)
	var userPrompts []string
	var err error

	err = skills.LoadSkills()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	loadedSkills := skills.GetLoadedSkills()

	// Advertise skills
	if sp := skills.FormatSystemPrompt(loadedSkills); sp != "" {
		systemPrompts = append(systemPrompts, sp)
	}

	// Expand requested skills
	userPrompts = append(userPrompts, skills.ExpandPrompt(loadedSkills, prompt)...)

	if len(userPrompts) > 0 {
		err = run(ctx, userPrompts, systemPrompts)
	} else {
		err = run(ctx, []string{prompt}, systemPrompts)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
