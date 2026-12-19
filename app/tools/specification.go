package tools

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
)

type ToolSpec struct {
	Name               string
	Description        string
	Properties         map[string]any
	RequiredProperties []string
	Handler            func(ctx context.Context, args map[string]any) (string, error)
}

var tools = []ToolSpec{
	{
		Name:        "Read",
		Description: "Read and return the contents of a file",
		Properties: map[string]any{
			"file_path": map[string]any{
				"type":        "string",
				"description": "The path to the file to read",
			},
		},
		RequiredProperties: []string{"file_path"},
		Handler:            readFile,
	},
	{
		Name:        "Write",
		Description: "Write content to a file",
		Properties: map[string]any{
			"file_path": map[string]any{
				"type":        "string",
				"description": "The path to the file to write to",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "The content to write to the file",
			},
		},
		RequiredProperties: []string{"file_path", "content"},
		Handler:            writeToFile,
	},
	{
		Name:        "Bash",
		Description: "Execute a shell command",
		Properties: map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "The command to execute",
			},
		},
		RequiredProperties: []string{"command"},
		Handler:            execCommand,
	},
	{
		Name:        "Skill",
		Description: "Load a skill's instructions into the conversation",
		Properties: map[string]any{
			"name": map[string]any{
				"type":        "string",
				"description": "The name of the skill to use",
			},
			"args": map[string]any{
				"type":        "string",
				"description": "Optional arguments for the skill",
			},
		},
		RequiredProperties: []string{"command"},
		Handler:            loadSkillBody,
	},
	{
		Name:        "LSP",
		Description: "Returns the file, line, and character where a symbol is defined, or where a definition is referenced.",
		Properties: map[string]any{
			"operation": map[string]any{
				"type": "string",
				"enum": []string{"goToDefinition", "findReferences"},
			},
			"filePath": map[string]any{
				"type":        "string",
				"description": "Absolute path, or a path relative to the agent's current working directory.",
			},
			"line": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "1-based line number of the symbol.",
			},
			"character": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "1-based character offset in UTF-16 code units (same as character count for ASCII).",
			},
		},
		RequiredProperties: []string{"operation", "filePath", "line", "character"},
		Handler:            handleLSP,
	},
}

func GetToolSpecs() []openai.ChatCompletionToolUnionParam {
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
