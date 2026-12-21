package projectRecords

import (
	"crypto/ed25519"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"path/filepath"
	"testing"
)

func draftJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func installedRules(t *testing.T, rules []installedDraftRule) (*PolicyStore, string, DraftRuleAnchor) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "records.db")
	pub, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key, engineer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	sign := func(k ed25519.PrivateKey, domain string, v any) *draftRuleSigned {
		body := draftJSON(t, v)
		return &draftRuleSigned{body, ed25519.Sign(k, append([]byte("syseng/uc01/"+domain+"/v1\x00"), body...))}
	}
	enrollment := sign(root, "enrollment", draftRuleEnrollment{"proj", "engineer", "credential", key})
	policy := sign(engineer, "policy", draftRulePolicy{"proj", "engineer", "credential", "activation-1", "rules", "v1", "snapshot", "model/main.sysml", draftJSON(t, rules)})
	transition := sign(root, "transition", draftRuleTransition{1, "proj", path, "active", "activation-1", signedDraftDigest(enrollment), signedDraftDigest(policy)})
	anchor := DraftRuleAnchor{pub, 1, draftDigest(transition.Body), "proj", "snapshot", "model/main.sysml"}
	if err := ProvisionDraftRuleState(t.Context(), path, anchor, draftJSON(t, draftRuleBundle{enrollment, policy, *transition})); err != nil {
		t.Fatal(err)
	}
	s, err := OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path, anchor
}

func draftWork() bc.UC01AffectedDraft {
	base := bc.BoundModelSelection{Scope: bc.EvidenceScope{ProjectId: "proj", SnapshotId: "snapshot"}, ModelEntry: "model/main.sysml"}
	return bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: base, StageName: "Needs", Fingerprint: "candidate"}, ModelElements: []string{"Pump"}, ModelingPatterns: []string{"part"}}
}

func TestCurrentDraftRules(t *testing.T) {
	rules := []installedDraftRule{
		{"allow", "allow", "element", "Pump", ""},
		{"one", "prohibit", "element", "Pump", ""},
		{"two", "prohibit", "pattern", "part", ""},
		{"ex-one", "exception", "element", "Pump", "one"},
		{"ex-two", "exception", "pattern", "part", "two"},
	}
	for _, tc := range []struct {
		name  string
		rules []installedDraftRule
		allow bool
	}{
		{"empty", rules[:0], false}, {"no allow", rules[1:], false}, {"overlap", rules[:3], false}, {"partial", rules[:4], false}, {"full", rules, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, path, a := installedRules(t, tc.rules)
			w := draftWork()
			id, r, err := currentDraftRules(t.Context(), s.db, path, a, w)
			if err != nil || id.EngineerPrincipalId != "engineer" || id.EnrollmentId != "credential" || draftAllowed(r) != tc.allow {
				t.Fatalf("authority=%+v rules=%+v err=%v", id, r, err)
			}
			w.Candidate.Base.Scope.SnapshotId = "other"
			if _, _, err := currentDraftRules(t.Context(), s.db, path, a, w); err == nil {
				t.Fatal("stale scope")
			}
			a.Generation++
			if _, _, err := currentDraftRules(t.Context(), s.db, path, a, draftWork()); err == nil {
				t.Fatal("stale activation")
			}
		})
	}
}
