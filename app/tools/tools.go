package tools

import (
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go/v3"
)

func ExecuteToolCalls(calls []openai.ChatCompletionMessageToolCallUnion) []openai.ChatCompletionMessageParamUnion {
	results := make([]openai.ChatCompletionMessageParamUnion, 0, len(calls))

	for _, call := range calls {
		output, err := executeToolCall(call)
		if err != nil {
			output = err.Error()
		}
		results = append(results, openai.ToolMessage(output, call.ID))
	}
	return results
}

func executeToolCall(call openai.ChatCompletionMessageToolCallUnion) (string, error) {
	args := make(map[string]any, 2)
	err := json.Unmarshal([]byte(call.Function.Arguments), &args)
	if err != nil {
		return "", fmt.Errorf("Error: invalid JSON arguments for %s: %v", call.Function.Name, err)
	}

	for _, t := range tools {
		if t.Name == call.Function.Name {
			return t.Handler(args)
		}
	}

	return "", fmt.Errorf("Unexpected tool call function `%s`", call.Function.Name)
}
