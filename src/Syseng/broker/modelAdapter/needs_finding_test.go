package modeladapter

import (
	"encoding/json"
	"reflect"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestNameConflictRequiresExactDeclarationCoverage(t *testing.T) {
	for _, fault := range []string{"complete", "missing", "extra", "duplicate", "file", "code", "overlap", "unresolved", "changed"} {
		t.Run(fault, func(t *testing.T) {
			var report validationReport
			if err := json.Unmarshal([]byte(`{"diagnostics":[
 {"pass":"name-resolution","code":"name-conflict","file":"/staged/a.sysml","severity":"warning","line":1,"column":25},
 {"pass":"name-resolution","code":"name-conflict","file":"/staged/a.sysml","severity":"warning","line":1,"column":41}]}`), &report); err != nil {
				t.Fatal(err)
			}
			decl := func(id, kind string, start, end int) DraftElement {
				return DraftElement{ID: id, Kind: kind, span: declarationSpan{NeedsNameSite{1, start}, NeedsNameSite{1, end}}}
			}
			inspected := &needsInspection{candidate: bc.UC01DraftCandidate{StageName: "Needs", Fingerprint: "pin"}, declarations: []DraftElement{decl("Pump", "Package", 1, 49), decl("a", "PartDefinition", 16, 31), decl("b", "PartDefinition", 32, 47)}}
			m := needsMapping{sites: map[string]NeedsNameSite{"a": {1, 25}, "b": {1, 41}}}
			m.checked.Store(inspected)
			call := bc.ModelEvidenceCall{ModelEntry: "a.sysml", Draft: []bc.SourceFile{{Path: "a.sysml"}}, RegisteredDraftValidation: &bc.UC01RegisteredDraftValidation{}}
			src := &call.RegisteredDraftValidation.Registration.Source
			src.Revision.StageName = "Needs"
			src.Revision.Fingerprint = "pin"
			switch fault {
			case "missing":
				delete(m.sites, "a")
			case "extra":
				m.sites["extra"] = NeedsNameSite{1, 1}
			case "duplicate":
				report.Diagnostics[1].Column = 25
			case "file":
				report.Diagnostics[1].File = "/other/a.sysml"
			case "code":
				report.Diagnostics[1].Code = "other"
			case "overlap":
				inspected.declarations = append(inspected.declarations, decl("other", "PartDefinition", 32, 47))
			case "unresolved":
				inspected.declarations[2].span = declarationSpan{}
			case "changed":
				src.Revision.Fingerprint = "stale"
			}
			original := bc.ModelDiagnostics{Entries: []bc.ModelDiagnostic{{Text: "private one"}, {Text: "private two"}}}
			out := bc.ModelDiagnostics{Entries: append([]bc.ModelDiagnostic{}, original.Entries...)}
			ok := m.attribute(call, report, "/staged/a.sysml", &out)
			if fault != "complete" {
				if ok || !reflect.DeepEqual(original, out) {
					t.Fatal("partial or unverified disclosure")
				}
				return
			}
			if !ok || *out.Entries[0].SourceLocation != "a" || *out.Entries[1].SourceLocation != "b" || out.Entries[0].Text != "name-resolution/name-conflict" {
				t.Fatal("wrong finding")
			}
		})
	}
}
