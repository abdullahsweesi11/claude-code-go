package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/client"
	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		fmt.Fprint(os.Stderr, "error: missing prompt\n")
		os.Exit(1)
	}

	client.InitClient(tools.GetToolSpecs(), tools.ExecuteToolCalls)
	err := lsp.InitLSP()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	var systemPrompts = make([]string, 0, 1)
	var userPrompts []string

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
		err = client.Run(ctx, userPrompts, systemPrompts)
	} else {
		err = client.Run(ctx, []string{prompt}, systemPrompts)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
