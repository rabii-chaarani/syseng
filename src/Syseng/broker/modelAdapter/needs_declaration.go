package modeladapter

import "encoding/json"

type declarationSpan struct{ start, end NeedsNameSite }

func declarationLocation(record map[string]json.RawMessage) declarationSpan {
	var s declarationSpan
	for field, to := range map[string]*int{"sysx:sourceLine": &s.start.Line, "sysx:sourceColumn": &s.start.Column, "sysx:sourceEndLine": &s.end.Line, "sysx:sourceEndColumn": &s.end.Column} {
		if json.Unmarshal(record[field], to) != nil || *to <= 0 {
			return declarationSpan{}
		}
	}
	return s
}

// Only one exact source is supported. The enclosing package is not a part.
// Resolve the smallest containing declaration and reject ambiguous spans.
func (i *needsInspection) partAt(site NeedsNameSite) string {
	var best DraftElement
	for _, e := range i.declarations {
		if e.Kind == "PartDefinition" && e.span.start.Line == 0 {
			return ""
		}
		if !e.span.contains(site) {
			continue
		}
		switch {
		case best.ID == "":
			best = e
		case best.span == e.span:
			return ""
		case best.span.encloses(e.span):
			best = e
		case !e.span.encloses(best.span):
			return ""
		}
	}
	if best.Kind != "PartDefinition" {
		return ""
	}
	return best.ID
}

func (s declarationSpan) contains(p NeedsNameSite) bool {
	return s.start.Line > 0 && (p.Line > s.start.Line || p.Line == s.start.Line && p.Column >= s.start.Column) &&
		(p.Line < s.end.Line || p.Line == s.end.Line && p.Column < s.end.Column)
}

func (s declarationSpan) encloses(t declarationSpan) bool {
	return s.contains(t.start) && (s.end.Line > t.end.Line || s.end.Line == t.end.Line && s.end.Column >= t.end.Column)
}
