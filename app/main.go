package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/history"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	InitClient()

	history.InsertMessage(openai.UserMessage(prompt))

	for {
		resp, err := SendMessage(history.GetHistory())
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		} else if len(resp.Choices) > 1 {
			panic("Multiple (>1) choices in response")
		}

		assistantMsg := resp.Choices[0].Message
		history.InsertMessage(assistantMsg.ToParam())

		if len(assistantMsg.ToolCalls) == 0 {
			fmt.Println(assistantMsg.Content)
			break
		}

		tools.ParseToolCalls(assistantMsg.ToolCalls)
	}

	// TODO: Uncomment the line below to pass the first stage
	// fmt.Print(resp.Choices[0].Message.Content)
}
