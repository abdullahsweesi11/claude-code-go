package tools

import (
	"fmt"
	"os"
)

func readFile(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	fmt.Println(string(content))
	return nil
}
