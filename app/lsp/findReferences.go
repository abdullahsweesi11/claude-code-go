package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
)

func FindReferences(filePath string, line, character int) (map[string][]string, int, error) {
	if client == nil {
		return nil, 0, errors.New("LSP client has not been initialized")
	}

	wd, absoluteURI, content, err := getFileInfo(filePath)
	if err != nil {
		return nil, 0, err
	}

	_, err = checkAndOpenFile(absoluteURI, content)
	if err != nil {
		return nil, 0, err
	}

	rawResult, err := client.Call(
		"request",
		generateFindReferencesPayload(
			absoluteURI,
			line-1,
			character-1,
		),
	)
	if err != nil {
		return nil, 0, err
	}

	var locs []lspLocation
	err = json.Unmarshal(rawResult, &locs)
	if err != nil {
		return nil, 0, fmt.Errorf("JSON unmarshalling error: %v", err)
	}

	modelResults, numRefs, err := convertLocationsToModelFormat(locs, wd)
	if err != nil {
		return nil, 0, err
	}

	return modelResults, numRefs, nil
}

func generateFindReferencesPayload(uri string, line, character int) map[string]any {
	return map[string]any{
		"method": "textDocument/references",
		"params": map[string](map[string]any){
			"textDocument": map[string]any{"uri": uri},
			"position":     map[string]any{"line": line, "character": character},
			"context":      map[string]any{"includeDeclaration": true},
		},
	}
}

func convertLocationsToModelFormat(locs []lspLocation, wd string) (fileToRefs map[string][]string, numRefs int, err error) {
	fileToRefs = make(map[string][]string, 8)

	for _, loc := range locs {
		if loc.URI == "" {
			return nil, 0, errors.New("missing uri in language server's response")
		}

		if loc.Range == nil || loc.Range.Start == nil || loc.Range.End == nil {
			return nil, 0, errors.New("missing range information in lanaguage server's response")
		}

		if loc.Range.Start.Line == nil || loc.Range.Start.Character == nil {
			return nil, 0, errors.New("missing start position information in language server's response")
		}

		if loc.Range.End.Line == nil || loc.Range.End.Character == nil {
			return nil, 0, errors.New("missing end position information in language server's response")
		}

		relPath, err := decodeAbsoluteURI(loc.URI, wd)
		if err != nil {
			return nil, 0, err
		}

		if _, ok := fileToRefs[relPath]; !ok {
			fileToRefs[relPath] = make([]string, 0, 4)
		}

		line := *loc.Range.Start.Line + 1
		character := *loc.Range.Start.Character + 1
		fmt.Println(line, character)

		fileToRefs[relPath] = append(fileToRefs[relPath], fmt.Sprintf("%d:%d", line, character))
		numRefs++
	}

	return fileToRefs, numRefs, nil
}
