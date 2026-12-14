package history

import "github.com/openai/openai-go/v3"

var history = make([]openai.ChatCompletionMessageParamUnion, 0, 5)

func GetHistory() []openai.ChatCompletionMessageParamUnion {
	return history
}

func InsertMessage(message openai.ChatCompletionMessageParamUnion) {
	history = append(history, message)
}
