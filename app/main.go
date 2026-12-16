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

		requestedSkills := make([]string, 0, 10)
		skillArgs := make([]string, 0, 10)
		expanding := true
		// Handle slash commands
		for _, item := range strings.Fields(prompt) {
			if expanding && len(item) > 1 && item[0] == '/' {
				name := item[1:]
				if _, ok := modelSkills[name]; ok {
					requestedSkills = append(requestedSkills, name)
					continue
				}
			}
			skillArgs = append(skillArgs, item)
			expanding = false
		}

		skillUserPrompts := make([]string, 0, len(requestedSkills))

		for _, name := range requestedSkills {
			s, ok := modelSkills[name]
			if !ok {
				fmt.Fprintf(os.Stderr, "error: %v\n", fmt.Errorf("Error: could not find skill `%s`", name))
				os.Exit(1)
			}

			skillUserPrompts = append(skillUserPrompts, skills.HandleArguments(s.Body, skillArgs))

		}

		userPrompts = append(userPrompts, skillUserPrompts...)
	}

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
