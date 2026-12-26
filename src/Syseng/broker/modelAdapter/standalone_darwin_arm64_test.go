package modeladapter

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/draftcontext"
)

func TestStandaloneCodebaseDraft(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	root := t.TempDir()
	a := Adapter{Scope: bc.EvidenceScope{ProjectId: "project", SnapshotId: "revision"}, SysML: "sysml", SnapshotRoot: root}
	q := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationValidate, Scope: a.Scope, ModelEntry: "model/SubmittedDraft.sysml", Draft: []bc.SourceFile{{Path: "model/SubmittedDraft.sysml", Contents: "package Review { part def Command; }"}}, Exchange: &bc.EvidenceExchange{InvocationId: "call", RequestId: "first"}}
	if ordinary := a.handle(t.Context(), q); ordinary.Blocker == nil {
		t.Fatal("ordinary request accepted absent model")
	}
	a.standalone = true
	if a.handle(t.Context(), q).Blocker == nil {
		t.Fatal("unbound standalone submission")
	}
	ctx := draftcontext.WithSubmission(t.Context())
	got := a.handle(ctx, q)
	if got.Blocker != nil {
		t.Fatal(*got.Blocker)
	}
	if got.DraftFingerprint == nil || *got.DraftFingerprint != draftFingerprint(q.Draft) || got.Diagnostics != nil {
		t.Fatal("did not validate exact submitted bytes")
	}
}
