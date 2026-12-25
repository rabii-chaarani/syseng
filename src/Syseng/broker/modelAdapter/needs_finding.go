package modeladapter

import (
	"context"
	"maps"
	"slices"
	"sync/atomic"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
)

// NeedsNameSite is the independently reviewed diagnostic position in the pinned file.
type NeedsNameSite struct{ Line, Column int }

func (m NeedsInventory) NameSites() map[string]NeedsNameSite {
	sites := map[string]NeedsNameSite{}
	for _, c := range m.After {
		if c.NameConflict != nil {
			sites[c.Element.ID] = *c.NameConflict
		}
	}
	return sites
}

type needsMapping struct {
	sites   map[string]NeedsNameSite
	checked atomic.Pointer[needsInspection]
}

type needsInspection struct {
	candidate    bc.UC01DraftCandidate
	declarations []DraftElement
}

// NeedsSession keeps the reviewed source positions local to one registered edit.
func (a Adapter) NeedsSession(inventory DraftInventoryProvider, sites map[string]NeedsNameSite) designwork.Open {
	return func(ctx context.Context, prior []bc.UC01WorkingDraftSource, files []bc.SourceFile) (designwork.Session, error) {
		if inventory == nil || len(prior) != 0 {
			return designwork.Session{}, errIncompleteDraft
		}
		local := a
		local.needs = &needsMapping{sites: maps.Clone(sites)}
		observe := func(ctx context.Context, c bc.UC01DraftCandidate, elements []DraftElement) (DraftInventory, error) {
			records := slices.Clone(elements)
			for i := range elements {
				elements[i].span = declarationSpan{}
			}
			verified, err := inventory(ctx, c, elements)
			if err == nil && c.Fingerprint != "" && !local.needs.checked.CompareAndSwap(nil, &needsInspection{c, records}) {
				return DraftInventory{}, errIncompleteDraft
			}
			return verified, err
		}
		return local.DraftSession(observe)(ctx, prior, files)
	}
}

func (m *needsMapping) attribute(call bc.ModelEvidenceCall, report validationReport, path string, out *bc.ModelDiagnostics) bool {
	i := m.checked.Load()
	if out == nil || i == nil || len(call.Draft) != 1 || len(report.Diagnostics) < 2 || len(report.Diagnostics) != len(m.sites) || len(out.Entries) != len(m.sites) {
		return false
	}
	source := call.RegisteredDraftValidation.Registration.Source
	if i.candidate.Base != source.Base || i.candidate.StageName != "Needs" || source.Revision.StageName != "Needs" || i.candidate.Fingerprint != source.Revision.Fingerprint || call.Draft[0].Path != call.ModelEntry {
		return false
	}
	seen := map[string]bool{}
	resolved := make([]bc.ModelDiagnostic, len(report.Diagnostics))
	for j, d := range report.Diagnostics {
		if d.Code != "name-conflict" || d.Pass != "name-resolution" || d.Severity != "warning" || d.File != path {
			return false
		}
		site := NeedsNameSite{d.Line, d.Column}
		id := i.partAt(site)
		if id == "" || seen[id] || m.sites[id] != site {
			return false
		}
		seen[id] = true
		resolved[j] = bc.ModelDiagnostic{Severity: d.Severity, Text: d.Pass + "/" + d.Code, SourceLocation: &id}
	}
	out.Entries = resolved
	return true
}
