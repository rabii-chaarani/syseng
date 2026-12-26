package observationwire

import (
	"errors"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestImpactEvidenceSchema(t *testing.T) {
	const name = "syseng_assess_impact_with_evidence"
	const prefix = `{"repository":{"snapshotKey":"head"},"targets":["a","a"],`
	valid := []string{`"kind":"proposed"}`, `"kind":"completed"}`, `"kind":"proposed","proposal":{}}`, `"kind":"completed","completedBase":{"snapshotKey":"head"}}`, `"kind":"proposed","proposal":{"removedRelations":["r","r"],"replacements":[{"supersedes":"old","replacement":{"identity":"n","origin":"a","affected":"b"}}]}}`}
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "0")
	if _, err := DecodeCatalogCall(name, []byte(prefix+valid[0])); !errors.Is(err, ErrUnknownTool) {
		t.Fatal("disabled tool decoded", err)
	}
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	for _, tail := range valid {
		call, err := DecodeCatalogCall(name, []byte(prefix+tail))
		if err != nil {
			t.Fatal(err)
		}
		typed := call.(api.AssessChangeImpactWithEvidenceCall)
		if len(typed.Targets) != 2 {
			t.Fatal("lost repeated target")
		}
		if op, err := CatalogOperation(typed); err != nil || op != name {
			t.Errorf("wrong operation %s %v", op, err)
		}
	}
	for _, bad := range []string{`"kind":"future"}`, `"kind":"proposed","completedBase":{"snapshotKey":"x"}}`, `"kind":"completed","proposal":{}}`, `"kind":"completed","completedBase":null}`, `"kind":"completed","completedBase":{"snapshotKey":"\u00a0"}}`, `"kind":"proposed","proposal":{"removedElements":[null]}}`, `"kind":"proposed","proposal":{"replacements":[{"supersedes":"x"}]}}`, `"kind":"proposed","proposal":{"addedRelations":[{"identity":"x","origin":"a","affected":"b","trusted":true}]}}`, `"kind":"proposed","kind":"completed"}`, `"kind":"completed","caller":"other"}`} {
		if call, err := DecodeCatalogCall(name, []byte(prefix+bad)); err == nil || call != nil || errors.Is(err, ErrUnknownTool) {
			t.Errorf("unexpected result %q: %T %v", bad, call, err)
		}
	}
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "0")
	if _, ok := CatalogTools()[name]; ok {
		t.Fatal("tool still advertised after disable")
	}
	if _, err := CatalogOperation(api.AssessChangeImpactWithEvidenceCall{}); !errors.Is(err, ErrUnknownTool) {
		t.Fatal("operation still enabled", err)
	}
}
