package tools

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/client"
	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/openai/openai-go/v3"
)

func getArgument(args map[string]any, key string) (string, error) {
	rawValue, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing '%s' parameter", key)
	}

	value, ok := rawValue.(string)
	if !ok {
		return "", fmt.Errorf("'%s' argument was %T (expected string)", key, rawValue)
	}

	return value, nil
}

func readFile(ctx context.Context, args map[string]any) (string, error) {
	filePath, err := getArgument(args, "file_path")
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
	filePath, err := getArgument(args, "file_path")
	if err != nil {
		return "", err
	}
	content, err := getArgument(args, "content")
	if err != nil {
		return "", err
	}

	err = os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return "", err
	}

	return "File written successfully", nil
}

func execCommand(ctx context.Context, args map[string]any) (string, error) {
	command, err := getArgument(args, "command")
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
	skillName, err := getArgument(args, "name")
	if err != nil {
		return "", err
	}

	stringSkillArgs, err := getArgument(args, "args")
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
	return "LSP is not implemented yet", nil
}
