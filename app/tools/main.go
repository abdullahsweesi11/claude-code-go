package tools

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
)

func ParseToolCalls(choices []openai.ChatCompletionChoice) (err error) {
	for _, choice := range choices {
		calls := choice.Message.ToolCalls

		for _, call := range calls {
			args := make(map[string]any, 1) // capacity set to expected number of arguments at this stage
			json.Unmarshal([]byte(call.Function.Arguments), &args)

			switch call.Function.Name {
			case "Read":
				rawFilePath, ok := args["FilePath"]
				if !ok {
					return errors.New("Missing 'FilePath' parameter in Read tool call")
				}

				filePath, ok := rawFilePath.(string)
				if !ok {
					return fmt.Errorf("'FilePath' argument was %T (expected string)", filePath)
				}

				err = readFile(filePath)
			default:
				err = errors.New("Unexpected tool call function")
			}
		}
	}
	return
}
