package lsp

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
)

var client *LSPClient

var lastSentVersion = make(map[string]int, 5) // maps file URI to latest version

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

func generateDidChangePayload(uri, newContent string) map[string]any {
	return map[string]any{
		"method": "textDocument/didChange",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":     uri,
				"version": lastSentVersion[uri] + 1,
			},
			"contentChanges": []map[string]any{
				{
					"text": newContent,
				},
			},
		},
	}
}

func encodeAbsoluteURI(filePath, wd string) (string, error) {
	if filepath.IsAbs(filePath) {
		return "", errors.New("file path is already absolute")
	}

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

// Returns the agent's working directory, absolute URI path of the requested file,
// and the file's contents
func getFileInfo(filePath string) (wd, absoluteURI, content string, err error) {
	wd, err = os.Getwd()
	if err != nil {
		return "", "", "", err
	}

	absoluteURI, err = encodeAbsoluteURI(filePath, wd)
	if err != nil {
		return "", "", "", err
	}

	contentBytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", "", "", err
	}

	return wd, absoluteURI, string(contentBytes), nil
}

// Returns whether the file was already opened or not
func checkAndOpenFile(absoluteURI, content string) (bool, error) {
	if _, opened := lastSentVersion[absoluteURI]; !opened {
		_, err := client.Call(
			"notify",
			generateDidOpenPayload(
				absoluteURI,
				client.ExtensionToLanguage[filepath.Ext(absoluteURI)],
				string(content),
			),
		)
		if err != nil {
			return false, err
		}
		lastSentVersion[absoluteURI] = 1
		return false, nil
	}
	return true, nil
}

func SynchronizeEdits(filePath, newContent string) error {
	if client == nil {
		return nil
	}

	_, absoluteURI, _, err := getFileInfo(filePath)
	if err != nil {
		return err
	}

	alreadyOpened, err := checkAndOpenFile(absoluteURI, newContent)
	if err != nil {
		return err
	}

	if !alreadyOpened {
		return nil
	}

	_, err = client.Call(
		"notify",
		generateDidChangePayload(
			absoluteURI,
			newContent,
		),
	)
	if err != nil {
		return err
	}
	lastSentVersion[absoluteURI] += 1

	return nil
}
