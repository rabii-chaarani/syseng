package projectRecords

import (
	"context"
	"encoding/json"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type observedNativeHead struct {
	DraftWriter
	reads   int
	request bc.UC01DraftPreparationRead
	head    designwork.Head
	err     error
}

func (r *observedNativeHead) DraftHead(ctx context.Context, a api.AgentAttempt, q bc.UC01DraftPreparationRead, check firstCheck) (designwork.Head, error) {
	r.reads++
	r.request = q
	r.head, r.err = r.DraftWriter.DraftHead(ctx, a, q, check)
	return r.head, r.err
}

func admittedNativeDraft(t *testing.T) (*gateway.SourcePublication, api.DesignCall, *observedNativeHead, string) {
	t.Helper()
	t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
	_, a, w, o := draftFixture(t)
	a.ProfileId = "claude-code"
	a.ActualRoute = a.Operation
	call := api.DesignCall{Draft: &owner.DraftProposal{StageName: "Needs", BaseRevision: o.Commit.Source.Base.Scope.SnapshotId, Files: o.Commit.Source.Overlay}}
	_, fp, err := gateway.BindDesignDraft(call)
	if err != nil {
		t.Fatal(err)
	}
	a.RequestFingerprint = &fp
	results := make(chan *bc.ProjectRecordsResult, 1)
	results <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{ProjectId: a.Caller.ProjectId, AttemptId: a.AttemptId, Operation: a.Operation, PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}}
	g := gateway.OperationGateway{Records: bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: results}, BindAgentCall: gateway.BindDesignDraft, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	p, _, err := g.AdmitDesignPublication(t.Context(), a, api.AgentDispatch{Attempt: a, Request: call}, "original")
	requireDraftValue(t, "admission", err, nil)
	requireDraftValue(t, "admitted", p != nil, true)
	return p, call, &observedNativeHead{DraftWriter: w}, o.Commit.ExpectedDesignVersion
}

func requireDraftValue[T comparable](t *testing.T, field string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", field, got, want)
	}
}

func TestNativeHeadReadFailureSuppressesReply(t *testing.T) {
	p, call, reader, _ := admittedNativeDraft(t)
	if err := saveRecord(t.Context(), reader.Store.db, reader.Anchor.Project, "", "", "design-version", "current", "different"); err != nil {
		t.Fatal(err)
	}
	staged, write, err := p.SettleNativeDraft(t.Context(), call, reader.Store, reader)
	requireDraftValue(t, "head failed", reader.err != nil, true)
	requireDraftValue(t, "settlement failed", err != nil, true)
	requireDraftValue(t, "reply", staged, nil)
	requireDraftValue(t, "write", write, bc.UC01DraftWriteDispositionNoAttempt)
}

func TestNativeMissingInventoryPreservesHead(t *testing.T) {
	p, call, reader, want := admittedNativeDraft(t)
	staged, write, err := p.SettleNativeDraft(t.Context(), call, reader.Store, reader)
	requireDraftValue(t, "settlement", err, nil)
	requireDraftValue(t, "staged", staged != nil, true)
	requireDraftValue(t, "write", write, bc.UC01DraftWriteDispositionNoAttempt)
	reader.requireHead(t, want)
	writes := 0
	outcome, err := p.Publish(t.Context(), staged, reader.Store, func(_ context.Context, payload []byte) error {
		writes++
		var reply api.DesignReply
		requireDraftValue(t, "reply decoding", json.Unmarshal(payload, &reply), nil)
		requireDraftValue(t, "terminal reply", reply, api.DesignReply{Outcome: api.UC01OutcomeUnavailable, Reason: "current draft preparation is unavailable"})
		return nil
	})
	requireDraftValue(t, "publication", err, nil)
	requireDraftValue(t, "outcome", outcome, "effect produced")
	requireDraftValue(t, "writes", writes, 1)
	version, readErr := readRecord[string](t.Context(), reader.Store.db, reader.Anchor.Project, "", "", "design-version", "current")
	requireDraftValue(t, "version read", readErr, nil)
	requireDraftValue(t, "persisted", version != nil, true)
	requireDraftValue(t, "version", *version, want)
}

func (reader *observedNativeHead) requireHead(t *testing.T, want string) {
	t.Helper()
	requireDraftValue(t, "head reads", reader.reads, 1)
	requireDraftValue(t, "read error", reader.err, nil)
	requireDraftValue(t, "invocation", reader.request.Exchange.InvocationId, "original")
	requireDraftValue(t, "read identified", reader.request.Exchange.RequestId != "", true)
	requireDraftValue(t, "head version", reader.head.Version, want)
}
