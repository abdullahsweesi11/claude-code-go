package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type diagnosticIssue struct {
	Range    *lspRange `json:"range"`
	Severity *int      `json:"severity"`
	Message  string    `json:"message"`
}

type notificationParams struct {
	URI         string            `json:"uri"`
	Version     *int              `json:"version"`
	Diagnostics []diagnosticIssue `json:"diagnostics"`
}

type notification struct {
	Method string              `json:"method"`
	Params *notificationParams `json:"params"`
}

type notificationsResponse struct {
	Cursor        *int           `json:"cursor"`
	Notifications []notification `json:"notifications"`
}

var seenIssues = make(map[string][]diagnosticIssue, 5) // maps file URI to set of diagnostic issues
var Delta = make(map[string][]diagnosticIssue)
var cursor = 0

func computeDelta(newIssues, oldIssues []diagnosticIssue) []diagnosticIssue {
	seen := make(map[diagnosticKey]struct{}, len(oldIssues))
	for _, o := range oldIssues {
		seen[o.Key()] = struct{}{}
	}

	var delta []diagnosticIssue
	for _, n := range newIssues {
		if _, exists := seen[n.Key()]; !exists {
			seen[n.Key()] = struct{}{}
			delta = append(delta, n)
		}
	}

	return delta
}

func ReadDiagnostics() error {
	if client == nil {
		return nil
	}

	res, err := client.Call(
		"notifications",
		map[string]any{
			"after":   cursor,
			"timeout": 0,
		},
	)
	if err != nil {
		return err
	}

	var response notificationsResponse
	err = json.Unmarshal(res, &response)
	if err != nil {
		return fmt.Errorf("JSON unmarshalling error: %v", err)
	}

	notifications, err := parseDiagnosticResponse(response)
	if err != nil {
		return err
	}

	uriToLatest := make(map[string][]diagnosticIssue)
	for _, n := range notifications {
		uri := n.Params.URI
		nextIssues := make([]diagnosticIssue, len(n.Params.Diagnostics))
		copy(nextIssues, n.Params.Diagnostics)
		uriToLatest[uri] = nextIssues // later notification in the same batch wins
	}

	nextDelta := make(map[string][]diagnosticIssue, len(uriToLatest))
	for uri, nextIssues := range uriToLatest {
		fileDelta := computeDelta(nextIssues, seenIssues[uri])
		if len(fileDelta) > 0 {
			nextDelta[uri] = fileDelta
		}
		seenIssues[uri] = nextIssues
	}

	Delta = nextDelta
	return nil

}

func parseDiagnosticResponse(res notificationsResponse) ([]notification, error) {
	if res.Notifications == nil {
		return nil, errors.New("missing notifications list in language server's response")
	}

	if res.Cursor == nil {
		return nil, errors.New("missing cursor in language server's response")
	}

	cursor = *res.Cursor
	finalResult := make([]notification, 0, len(res.Notifications))

	for _, n := range res.Notifications {
		if n.Method != "textDocument/publishDiagnostics" {
			continue
		}

		if n.Params == nil {
			return nil, errors.New("missing params array in language server's response")
		}

		if n.Params.URI == "" {
			return nil, errors.New("missing uri in language server's response")
		}

		if n.Params.Version != nil && *n.Params.Version != lastSentVersion[n.Params.URI] {
			continue
		}

		if n.Params.Diagnostics == nil {
			return nil, errors.New("missing diagnostics array in language server's response")
		}

		for i, d := range n.Params.Diagnostics {
			if d.Range == nil || d.Range.Start == nil || d.Range.End == nil {
				return nil, errors.New("missing range information in language server's response")
			}
			if d.Range.Start.Line == nil || d.Range.Start.Character == nil {
				return nil, errors.New("missing start position information in language server's response")
			}
			if d.Range.End.Line == nil || d.Range.End.Character == nil {
				return nil, errors.New("missing end position information in language server's response")
			}
			if d.Severity == nil {
				return nil, errors.New("missing severity in language server's response")
			}
			if d.Message == "" {
				return nil, errors.New("missing message in language server's response")
			}

			*d.Range.Start.Line++
			*d.Range.Start.Character++
			*d.Range.End.Line++
			*d.Range.End.Character++

			n.Params.Diagnostics[i] = d
		}

		finalResult = append(finalResult, n)
	}

	return finalResult, nil
}

func AppendDiagnostics(base string) string {
	if len(Delta) == 0 {
		return base
	}

	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: Could not get working directory")
	}

	var res strings.Builder
	res.WriteString(base)
	res.WriteString("\n\n<new-diagnostics>The following new diagnostic issues were detected:\n\n")

	for uri, diagnostics := range Delta {
		relPath, err := decodeAbsoluteURI(uri, wd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Warning: Could not get relative path (falling back to URI)")
			relPath = uri
		}

		fmt.Fprintf(&res, "\n%s:\n", relPath)

		for _, d := range diagnostics {
			line, char := 0, 0
			if d.Range != nil && d.Range.Start != nil {
				if d.Range.Start.Line != nil {
					line = *d.Range.Start.Line
				}
				if d.Range.Start.Character != nil {
					char = *d.Range.Start.Character
				}
			}
			fmt.Fprintf(&res, "[Line %d:%d] %s\n", line, char, d.Message)
		}
	}

	res.WriteString("</new-diagnostics>")

	Delta = make(map[string][]diagnosticIssue)

	return res.String()
}
