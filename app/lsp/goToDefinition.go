package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
)

func GoToDefinition(filePath string, line, character int) (string, error) {
	if client == nil {
		return "", errors.New("LSP client has not been initialized")
	}

	wd, absoluteURI, content, err := getFileInfo(filePath)
	if err != nil {
		return "", err
	}

	_, err = checkAndOpenFile(absoluteURI, content)
	if err != nil {
		return "", err
	}

	rawResult, err := client.Call(
		"request",
		generateGoToDefinitionPayload(
			absoluteURI,
			line-1,
			character-1,
		),
	)
	if err != nil {
		return "", err
	}

	var loc lspLocation
	err = json.Unmarshal(rawResult, &loc)
	if err != nil {
		return "", fmt.Errorf("JSON unmarshalling error: %v", err)
	}

	modelResult, err := convertLocationToModelFormat(loc, wd)
	if err != nil {
		return "", err
	}

	return modelResult, nil
}

func generateGoToDefinitionPayload(uri string, line, character int) map[string]any {
	return map[string]any{
		"method": "textDocument/definition",
		"params": map[string](map[string]any){
			"textDocument": map[string]any{"uri": uri},
			"position":     map[string]any{"line": line, "character": character},
		},
	}
}

func convertLocationToModelFormat(loc lspLocation, wd string) (def string, err error) {
	if loc.URI == "" {
		return "", errors.New("missing uri in language server's response")
	}

	if loc.Range == nil || loc.Range.Start == nil || loc.Range.End == nil {
		return "", errors.New("missing range information in lanaguage server's response")
	}

	if loc.Range.Start.Line == nil || loc.Range.Start.Character == nil {
		return "", errors.New("missing start position information in language server's response")
	}

	if loc.Range.End.Line == nil || loc.Range.End.Character == nil {
		return "", errors.New("missing end position information in language server's response")
	}

	relPath, err := decodeAbsoluteURI(loc.URI, wd)
	if err != nil {
		return "", err
	}

	line := *loc.Range.Start.Line + 1
	character := *loc.Range.Start.Character + 1

	return fmt.Sprintf("%s:%d:%d", relPath, line, character), nil
}
