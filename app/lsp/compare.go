package lsp

func ptrEqual[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (p *lspPosition) Equal(other *lspPosition) bool {
	if p == nil || other == nil {
		return p == other
	}

	return ptrEqual(p.Line, other.Line) && ptrEqual(p.Character, other.Character)
}

func (r *lspRange) Equal(other *lspRange) bool {
	if r == nil || other == nil {
		return r == other
	}

	return r.Start.Equal(other.Start) && r.End.Equal(other.End)
}

func (d diagnosticIssue) Equal(other diagnosticIssue) bool {
	return (d.Message == other.Message &&
		ptrEqual(d.Severity, other.Severity) &&
		d.Range.Equal(other.Range))
}

type diagnosticKey struct {
	Message      string
	HasSeverity  bool
	Severity     int
	HasRange     bool
	HasStart     bool
	HasStartLine bool
	StartLine    int
	HasStartChar bool
	StartChar    int
	HasEnd       bool
	HasEndLine   bool
	EndLine      int
	HasEndChar   bool
	EndChar      int
}

func (d diagnosticIssue) Key() diagnosticKey {
	k := diagnosticKey{Message: d.Message}

	if d.Severity != nil {
		k.HasSeverity = true
		k.Severity = *d.Severity
	}
	if r := d.Range; r != nil {
		k.HasRange = true
		if s := r.Start; s != nil {
			k.HasStart = true
			if s.Line != nil {
				k.HasStartLine = true
				k.StartLine = *s.Line
			}
			if s.Character != nil {
				k.HasStartChar = true
				k.StartChar = *s.Character
			}
		}
		if e := r.End; e != nil {
			k.HasEnd = true
			if e.Line != nil {
				k.HasEndLine = true
				k.EndLine = *e.Line
			}
			if e.Character != nil {
				k.HasEndChar = true
				k.EndChar = *e.Character
			}
		}
	}
	return k
}
