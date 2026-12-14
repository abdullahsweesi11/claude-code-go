package tools

import (
	"encoding/json"
	"fmt"

	"github.com/codecrafters-io/claude-code-starter-go/app/history"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
)

type ToolSpec struct {
	Name               string
	Description        string
	Properties         map[string]any
	RequiredProperties []string
}

var tools = []ToolSpec{
	{
		Name:        "Read",
		Description: "Read and return the contents of a file",
		Properties: map[string]any{
			"FilePath": map[string]any{
				"Type":        "string",
				"Description": "The path to the file to read",
			},
		},
		RequiredProperties: []string{"FilePath"},
	},
}

func GetToolSpec() []openai.ChatCompletionToolUnionParam {
	var result = make([]openai.ChatCompletionToolUnionParam, len(tools))

	for i, t := range tools {
		result[i] = openai.ChatCompletionToolUnionParam{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Type: "function",
				Function: openai.FunctionDefinitionParam{
					Name:        t.Name,
					Description: param.Opt[string]{Value: t.Description},
					Parameters: openai.FunctionParameters{
						"type":       "object",
						"properties": t.Properties,
						"required":   t.RequiredProperties,
					},
				},
			},
		}
	}

	return result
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
		case "Read":
			rawFilePath, ok := args["FilePath"]
			if !ok {
				history.InsertMessage(openai.ToolMessage(
					"Error: missing 'FilePath' parameter in Read tool call",
					call.ID,
				))
				continue
			}

			filePath, ok := rawFilePath.(string)
			if !ok {
				history.InsertMessage(openai.ToolMessage(
					fmt.Sprintf("'FilePath' argument was %T (expected string)", rawFilePath),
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
