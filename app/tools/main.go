package tools

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/codecrafters-io/claude-code-starter-go/app/history"
	"github.com/openai/openai-go/v3"
)

func getArgument(args map[string]any, key string) (string, error) {
	rawValue, ok := args[key]
	if !ok {
		return "", errors.New("Error: missing 'file_path' parameter in Read tool call")
	}

	value, ok := rawValue.(string)
	if !ok {
		return "", fmt.Errorf("'file_path' argument was %T (expected string)", rawValue)
	}

	return value, nil
}

func ParseToolCalls(calls []openai.ChatCompletionMessageToolCallUnion) {
	for _, call := range calls {
		args := make(map[string]any, 1) // capacity set to expected number of arguments at this stage
		err := json.Unmarshal([]byte(call.Function.Arguments), &args)
		if err != nil {
			history.InsertMessage(openai.ToolMessage(
				fmt.Sprintf("Error: invalid JSON arguments for %s: %v", call.Function.Name, err),
				call.ID,
			))
			continue
		}

		switch call.Function.Name {
		case "Write":
			filePath, err := getArgument(args, "file_path")
			if err != nil {
				history.InsertMessage(openai.ToolMessage(
					err.Error(),
					call.ID,
				))
				continue
			}
			content, err := getArgument(args, "content")
			if err != nil {
				history.InsertMessage(openai.ToolMessage(
					err.Error(),
					call.ID,
				))
				continue
			}

			result, err := writeToFile(filePath, content)
			if err != nil {
				history.InsertMessage(openai.ToolMessage(
					fmt.Sprintf("Error writing to file %q: %v", filePath, err),
					call.ID,
				))
				continue
			}

			history.InsertMessage(openai.ToolMessage(result, call.ID))
		case "Read":
			filePath, err := getArgument(args, "file_path")
			if err != nil {
				history.InsertMessage(openai.ToolMessage(
					err.Error(),
					call.ID,
				))
				continue
			}

			content, err := readFile(filePath)
			if err != nil {
				history.InsertMessage(openai.ToolMessage(
					fmt.Sprintf("Error reading file %q: %v", filePath, err),
					call.ID,
				))
				continue
			}

			history.InsertMessage(openai.ToolMessage(content, call.ID))
		default:
			history.InsertMessage(openai.ToolMessage(
				fmt.Sprintf("Unexpected tool call function `%s`", call.Function.Name),
				call.ID,
			))
		}
	}
}
