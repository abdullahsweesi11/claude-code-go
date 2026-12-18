package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

var client *LSPClient
var openedFiles = make(map[string]struct{}, 5)

type lspPosition struct {
	Line      *int `json:"line"`
	Character *int `json:"character"`
}

type lspRange struct {
	Start *lspPosition `json:"start"`
	End   *lspPosition `json:"end"`
}

type lspLocation struct {
	URI   string    `json:"uri"`
	Range *lspRange `json:"range"`
}

func InitLSP() (err error) {
	client, err = LSPClientFromEnvironment()
	if err != nil {
		return err
	}
	return nil
}

func generateDidOpenPayload(uri, languageId, text string) map[string]any {
	return map[string]any{
		"method": "textDocument/didOpen",
		"params": map[string](map[string]any){
			"textDocument": map[string]any{
				"uri":        uri,
				"languageId": languageId,
				"version":    1,
				"text":       text,
			},
		},
	}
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

func encodeAbsoluteURI(filePath, wd string) (string, error) {
	absolutePath := filepath.Join(wd, filePath)
	uri := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absolutePath),
	}

	return uri.String(), nil
}

func decodeAbsoluteURI(uri, wd string) (string, error) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return "", err
	}

	relPath, err := filepath.Rel(wd, parsed.Path)
	if err != nil {
		return "", err
	}

	return relPath, nil
}

func convertToModelFormat(loc lspLocation, wd string) (string, error) {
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

func GoToDefinition(filePath string, line, character int) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	absoluteURI, err := encodeAbsoluteURI(filePath, wd)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	if _, opened := openedFiles[absoluteURI]; !opened {
		_, err = client.Call(
			"notify",
			generateDidOpenPayload(
				absoluteURI,
				client.ExtensionToLanguage[filepath.Ext(filePath)],
				string(content),
			),
		)
		if err != nil {
			return "", err
		}
		openedFiles[absoluteURI] = struct{}{}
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

	modelResult, err := convertToModelFormat(loc, wd)
	if err != nil {
		return "", err
	}

	return modelResult, nil
}
