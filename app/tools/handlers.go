package tools

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func getArgument(args map[string]any, key string) (string, error) {
	rawValue, ok := args[key]
	if !ok {
		return "", fmt.Errorf("Error: missing '%s' parameter", key)
	}

	value, ok := rawValue.(string)
	if !ok {
		return "", fmt.Errorf("'%s' argument was %T (expected string)", key, rawValue)
	}

	return value, nil
}

func readFile(args map[string]any) (string, error) {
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

func writeToFile(args map[string]any) (string, error) {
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

func execCommand(args map[string]any) (string, error) {
	command, err := getArgument(args, "command")
	if err != nil {
		return "", err
	}

	elems := strings.Fields(command)
	if len(elems) == 0 {
		return "", errors.New("Empty command cannot be run")
	}

	cmd := exec.Command(elems[0], elems[1:]...)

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
