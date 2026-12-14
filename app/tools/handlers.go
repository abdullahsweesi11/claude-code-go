package tools

import (
	"os"
)

func readFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func writeToFile(filePath string, content string) (string, error) {
	err := os.WriteFile(filePath, []byte(content), 0666)
	if err != nil {
		return "", err
	}

	return "File written successfully", nil
}
