package tools

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/client"
	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/openai/openai-go/v3"
)

func getArgument[T any](args map[string]any, key string) (T, error) {
	var zero T

	rawValue, ok := args[key]
	if !ok {
		return zero, fmt.Errorf("missing '%s' parameter", key)
	}

	if value, ok := rawValue.(T); ok {
		return value, nil
	}

	if _, wantInt := any(zero).(int); wantInt {
		if f, ok := rawValue.(float64); ok {
			if math.Trunc(f) != f {
				return zero, fmt.Errorf("'%s' argument was float (%v) not int", key, f)
			}
			return any(int(f)).(T), nil
		}
	}

	return zero, fmt.Errorf("'%s' argument was %T (expected %T)", key, rawValue, zero)
}

func readFile(ctx context.Context, args map[string]any) (string, error) {
	filePath, err := getArgument[string](args, "file_path")
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func writeToFile(ctx context.Context, args map[string]any) (string, error) {
	filePath, err := getArgument[string](args, "file_path")
	if err != nil {
		return "", err
	}
	content, err := getArgument[string](args, "content")
	if err != nil {
		return "", err
	}

	err = os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return "", err
	}

	err = lsp.SynchronizeEdits(filePath, content)
	if err != nil {
		return "", err
	}

	return "File written successfully", nil
}

func execCommand(ctx context.Context, args map[string]any) (string, error) {
	command, err := getArgument[string](args, "command")
	if err != nil {
		return "", err
	}

	cmd := exec.Command("sh", "-c", command)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return stdout.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return stdout.String(), err
	}

	return stdout.String(), nil
}

func loadSkillBody(ctx context.Context, args map[string]any) (string, error) {
	skillName, err := getArgument[string](args, "name")
	if err != nil {
		return "", err
	}

	stringSkillArgs, err := getArgument[string](args, "args")
	if err != nil {
		return "", err
	}
	skillArgs := strings.Fields(stringSkillArgs)

	loadedSkills := skills.GetLoadedSkills()
	skill, ok := loadedSkills[skillName]
	if !ok {
		return "", fmt.Errorf("Skill `%s` does not exist", skillName)
	}

	skillBody := skills.HandleArguments(skill.Body, skillArgs)

	// check whether the skill needs forking to a sub-agent
	if skill.Context == "fork" {
		history := make([]openai.ChatCompletionMessageParamUnion, 0, 5)
		history = append(history, openai.UserMessage(skillBody))

		forkedResult, err := client.AgentLoop(ctx, history)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Skill `%s` ran in a different context and returned: %s", skill.Name, forkedResult), nil
	}

	return skillBody, nil
}

func handleLSP(ctx context.Context, args map[string]any) (string, error) {
	operation, err := getArgument[string](args, "operation")
	if err != nil {
		return "", err
	}
	filePath, err := getArgument[string](args, "filePath")
	if err != nil {
		return "", err
	}
	line, err := getArgument[int](args, "line")
	if err != nil {
		return "", err
	}
	character, err := getArgument[int](args, "character")
	if err != nil {
		return "", err
	}

	switch operation {
	case "goToDefinition":
		loc, err := lsp.GoToDefinition(filePath, line, character)
		if err != nil {
			return "", fmt.Errorf("An error occurred while handling the LSP tool call:\n%w", err)
		}
		return fmt.Sprintf("Defined in %s", loc), nil
	case "findReferences":
		fileToRefs, numRefs, err := lsp.FindReferences(filePath, line, character)
		if err != nil {
			return "", fmt.Errorf("An error occurred while handling the LSP tool call:\n%w", err)
		}

		var res strings.Builder
		fmt.Fprintf(&res, "Found %d references across %d files:\n", numRefs, len(fileToRefs))

		for f, refs := range fileToRefs {
			fmt.Fprintf(&res, "\n%s:\n", f)
			for _, r := range refs {
				fmt.Fprintf(&res, "Line %s\n", r)
			}
		}

		fmt.Println(res.String())

		return res.String(), nil
	default:
		return "", fmt.Errorf("`%s` is not a valid operation", operation)
	}
}
