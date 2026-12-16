package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
)

func run(ctx context.Context, prompt string, systemPrompts []string) error {
	var history = make([]openai.ChatCompletionMessageParamUnion, 0, 5)

	for _, p := range systemPrompts {
		history = append(history, openai.SystemMessage(p))
	}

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

	var systemPrompts = make([]string, 0, 1)

	// Advertise skills
	modelSkills, err := skills.LoadSkills()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if len(modelSkills) > 0 {
		var skillsSystemPrompt strings.Builder
		skillsSystemPrompt.WriteString("You have access to the following skills:\n\n")
		for _, s := range modelSkills {
			fmt.Fprintf(&skillsSystemPrompt, "- %s: %s\n", s.Name, s.Description)
		}
		systemPrompts = append(systemPrompts, skillsSystemPrompt.String())

		// Handle slash commands
		if len(prompt) > 0 && prompt[0] == '/' {
			items := strings.Fields(prompt)
			skillName := items[0][1:]

			s, ok := modelSkills[skillName]
			if !ok {
				fmt.Fprintf(os.Stderr, "error: %v\n", fmt.Errorf("Error: could not find skill `%s`", skillName))
				os.Exit(1)
			}

			prompt = skills.HandleArguments(s.Body, items[1:])
		}
	}

	err = run(ctx, prompt, systemPrompts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
