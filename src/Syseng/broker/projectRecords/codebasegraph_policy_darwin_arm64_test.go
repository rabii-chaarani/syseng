//go:build syseng_codebasegraph

package projectRecords

import (
	"crypto/ed25519"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

	"path/filepath"
	"testing"
)

const selectedNote = "CBGNeeds__UsefulCodeUnderstanding___403_pnote0"
const expectedOverlay = "3b99a3d68635b3eb25a03ff3fc4bee9129d2668d337b1cf5c4f1e5e49240b8a6"
const expectedInventory = "1b76543671ac2d73068a0c735c06eda4d780ff86782cac4e317734846bd0edbb"

func TestCodebaseGraphStoreIsolation(t *testing.T) {
	s := pilotTestPaths(testPilotRoot)
	if registeredPilotStores(501, 461, s) || registeredPilotStores(461, 20, s) {
		t.Fatal("wrong OS identity")
	}
	if !registeredPilotStores(461, 461, s) {
		t.Error("dedicated broker cannot reach pilot stores")
	}
	if registeredPilotStores(461, 461, pilotTestPaths(testDiagnosticRoot)) {
		t.Error("pilot accepts the diagnostic trio")
	}
	s.Control = pilotTestPaths(testDiagnosticRoot).Control
	if registeredPilotStores(461, 461, s) {
		t.Error("mixed store locations")
	}
	s = pilotTestPaths(testPilotRoot)
	s.State.Base.Scope.SnapshotId = "other"
	if registeredPilotStores(461, 461, s) {
		t.Error("wrong registration")
	}
}

func pilotTestWork() bc.UC01AffectedDraft {
	return bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{StageName: "Needs", Base: pilotTestPaths(testPilotRoot).State.Base, Fingerprint: expectedOverlay},
		ModelElements: []string{selectedNote}, ModelingPatterns: []string{"sysx:Note"}, TouchedSlices: []string{"N1"},
		CandidateSlices: []api.UC01ArtifactSlice{{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases}}}
}

func testPolicyStore(t *testing.T) *PolicyStore {
	s, err := OpenPolicyStore(t.Context(), filepath.Join(t.TempDir(), "records.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func signedPilotFixture(t *testing.T) (DraftWriter, CodebaseGraphConsent, []byte) {
	w, consent, data, _ := signedPilotFixtureWithRoot(t)
	return w, consent, data
}

func signedPilotFixtureWithRoot(t *testing.T) (DraftWriter, CodebaseGraphConsent, []byte, ed25519.PrivateKey) {
	ctx := t.Context()
	store := testPolicyStore(t)
	pub, root, _ := ed25519.GenerateKey(nil)
	key, engineer, _ := ed25519.GenerateKey(nil)
	signed := func(k ed25519.PrivateKey, domain string, v any) *draftRuleSigned {
		body := draftJSON(t, v)
		return &draftRuleSigned{body, ed25519.Sign(k, append([]byte("syseng/uc01/"+domain+"/v1\x00"), body...))}
	}
	path := pilotTestPaths(testPilotRoot).Records
	base := pilotTestWork().Candidate.Base
	project := base.Scope.ProjectId
	consent := CodebaseGraphConsent{Challenge: [32]byte{32, 51}, EngineerKey: key}
	enrollmentID := draftDigest(append(consent.Challenge[:], key...))
	enrollment := signed(root, "enrollment", draftRuleEnrollment{project, "console-501", enrollmentID, key})
	policy := signed(engineer, "policy", draftRulePolicy{project, "console-501", enrollmentID, "activation-1", expectedOverlay, expectedInventory, base.Scope.SnapshotId, base.ModelEntry, draftJSON(t, []installedDraftRule{{"N1", "allow", "element", selectedNote, ""}})})
	tr := signed(root, "transition", draftRuleTransition{1, project, path, "active", "activation-1", signedDraftDigest(enrollment), signedDraftDigest(policy)})
	a := DraftRuleAnchor{pub, 1, draftDigest(tr.Body), project, base.Scope.SnapshotId, base.ModelEntry}
	data := draftJSON(t, draftRuleBundle{enrollment, policy, *tr})
	msg, err := consent.PolicyMessage()
	if err != nil || !ed25519.Verify(key, msg, policy.Signature) {
		t.Fatal("consent changed policy bytes")
	}
	transition, err := verifyDraftRulePackage(data, a, path, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.persistDraftRuleTransition(ctx, path, a, data, transition); err != nil {
		t.Fatal(err)
	}
	return DraftWriter{Store: store, Path: path, Anchor: a}, consent, data, root
}

func TestN1OnlyWorkAtWrite(t *testing.T) {
	ctx := t.Context()
	w, _, _ := signedPilotFixture(t)
	store := w.Store
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.authorize(ctx, tx, pilotTestWork(), nil)
	tx.Rollback()
	if err != nil {
		t.Fatal("exact N1 refused", err)
	}
	checkChangedWork(t, w)
}
func checkChangedWork(t *testing.T, w DraftWriter) {
	t.Helper()
	ctx, store := t.Context(), w.Store
	for _, which := range []string{"extra", "different-overlay", "other-stage", "another-slice"} {
		work := pilotTestWork()
		switch which {
		case "extra":
			work.ModelElements = append(work.ModelElements, "other")
		case "different-overlay":
			work.Candidate.Fingerprint = "other"
		case "other-stage":
			work.Candidate.StageName = "Requirements"
		case "another-slice":
			work.TouchedSlices = append(work.TouchedSlices, "N2")
		}
		tx, err := store.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, err = w.authorize(ctx, tx, work, nil)
		tx.Rollback()
		if err == nil {
			t.Errorf("authorized %s", which)
		}
	}
}

func TestN1ProtectedPackage(t *testing.T) {
	w, c, b := signedPilotFixture(t)
	ctx := t.Context()
	designAttemptForProject(t, w.Store, w.Anchor.Project)
	if who, err := w.DraftEngineer(ctx, pilotTestWork().Candidate.Base); err != nil || who != "console-501" {
		t.Fatal("wrong reviewer", err)
	}
	if _, r, err := currentDraftRules(ctx, w.Store.db, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: pilotTestWork().Candidate.Base}}); err != nil || draftAllowed(r) {
		t.Fatal("base lookup returned edit authority")
	}
	if err := ProvisionDraftRuleState(ctx, w.Path, w.Anchor, b); err == nil || err.Error() != "managed records require the protected opener" {
		t.Fatalf("generic provision escaped path check: %v", err)
	}
	checkTamperedPackage(t, w, c, b)
	if c.VerifyPackage(w.Anchor, b, []byte("unreviewed")) == nil {
		t.Fatal("unreviewed inventory")
	}
}

func checkTamperedPackage(t *testing.T, w DraftWriter, c CodebaseGraphConsent, b []byte) {
	t.Helper()
	for _, change := range []string{"enrollment", "policy", "transition", "root", "snapshot", "generation", "digest"} {
		a := w.Anchor
		bundle, _ := canonicalDraftRuleJSON[draftRuleBundle](b)
		switch change {
		case "enrollment":
			bundle.Enrollment.Signature[0] ^= 1
		case "policy":
			bundle.Policy.Signature[0] ^= 1
		case "transition":
			bundle.Transition.Signature[0] ^= 1
		case "root":
			a.Root = c.EngineerKey
		case "snapshot":
			a.Snapshot = "changed"
		case "generation":
			a.Generation++
		case "digest":
			a.TransitionDigest = "stale"
		}
		if _, err := verifyDraftRulePackage(draftJSON(t, bundle), a, w.Path, true); err == nil {
			t.Fatal(change)
		}
	}
}
