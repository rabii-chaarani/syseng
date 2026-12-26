//go:build darwin && arm64 && cgo

package broker

import (
	"context"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStandaloneNativeRestart(t *testing.T) {
	sysml := os.Getenv("SYSML")
	if sysml == "" {
		t.Skip("requires configured OpenSysML")
	}
	for _, k := range []string{"SYSENG_ENABLE_STANDALONE_DESIGN", "SYSENG_ENABLE_NATIVE_DESIGN", "SYSENG_ENABLE_MACOS_WORKER"} {
		t.Setenv(k, "1")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "")
	dir := t.TempDir()
	var call api.DesignCall
	if err := json.Unmarshal([]byte(`{"problemInput":{"text":"trace","supportingMaterialReferences":[]},"needsInput":{"problemContext":"testing","affectedStakeholders":["dev"],"desiredOutcomes":["evidence"],"rationale":["trust"]},"draft":{"stageName":"Needs","baseRevision":"new","files":[{"path":"Needs.sysml","contents":"package Invalid { part p : Missing; }"}]}}`), &call); err != nil {
		t.Fatal(err)
	}
	count := 0
	vote := ""
	reviewer := func(_ context.Context, project, stage, id, digest string, files []bc.SourceFile) (string, error) {
		if project != "example" || stage == "" || id == "" || len(digest) != 64 || len(files) != 1 || files[0] != call.Draft.Files[0] {
			t.Fatal("review mismatch")
		}
		count++
		return vote, nil
	}
	run := func(status string) *api.StandaloneDesignStatus {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		caller := api.AuthenticatedCaller{ProjectId: "example", PrincipalId: "codex-pilot", Role: api.CallerRoleAgent}
		tool, fp, err := bindNativeSourceCall(call)
		if err != nil {
			t.Fatal(err)
		}
		a := api.AgentAttempt{Caller: caller, AttemptId: rand.Text(), Operation: tool, ActualRoute: tool, ProfileId: "installed-codex", RequestFingerprint: &fp}
		store, err := pr.OpenPolicyStore(ctx, filepath.Join(dir, "pilot.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err = store.InitializeCurrentPolicies(ctx, []pr.CurrentAttemptPolicyConfig{{Caller: caller, Operation: tool, Workflow: "NativeDesign", PolicyRevision: "p1", Step: "Design", RequiredTool: tool, RequiredStep: "Design", StepPermits: true}}); err != nil {
			t.Fatal(err)
		}
		con := NewConnections()
		ready, done := make(chan struct{}), make(chan error, 1)
		go func() { done <- store.RunWithReadiness(ctx, con.SysengBrokerProjectRecordsAccess, ready) }()
		if err = waitForProjectRecords(ctx, cancel, ready, done); err != nil {
			t.Fatal(err)
		}
		defer func() { cancel(); <-done }()
		owner := &gateway.OperationGateway{Records: con.SysengBrokerGatewayRecords, BindAgentCall: bindNativeSourceCall, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
		routes := nativeGoSourceRoutes{attempts: &CodexAttemptRoutes{owner: owner}, policy: store, providers: nativeGoProviders{sysml: sysml, scratchParent: dir}, reviewer: reviewer}
		var reply api.DesignReply
		writer := &nativeSourceWriter{peer: ctx, invocationID: rand.Text(), attemptID: a.AttemptId, deliverDesign: func(_ context.Context, _ string, body []byte) error { return json.Unmarshal(body, &reply) }}
		report, err := routes.runDesignInvocation(ctx, api.AgentDispatch{Attempt: a, Request: call}, a, writer.invocationID, writer)
		if err != nil || !writer.confirmed || reply.Standalone == nil || reply.Standalone.Status != status {
			t.Fatalf("want %s got %+v status=%+v err=%v report=%+v", status, reply, reply.Standalone, err, report)
		}
		return reply.Standalone
	}
	bad := run("failed")
	if len(bad.Findings) == 0 || count != 0 {
		t.Fatal("invalid draft passed or reached engineer")
	}
	call.Draft.BaseRevision = bad.Revision
	call.Draft.Files[0].Contents = "package Example { part def Developer; }"
	pending := run("pending")
	run("pending")
	if count != 1 {
		t.Fatal("retry triggered a vote")
	}
	vote = "withheld"
	call.Draft.BaseRevision = "review:" + pending.Revision
	run("withheld")
	vote = "approved"
	call.Draft.BaseRevision = pending.Revision
	call.Draft.Files[0].Contents = "package Example { part def Developer; part dev : Developer; }"
	approved := run("approved")
	draft := call.Draft
	call.Draft = nil
	resumed := run("approved")
	if count != 3 || resumed.Revision != approved.Revision || resumed.NextStage != "Use cases" {
		t.Fatal("lost approved state or replayed decision")
	}
	call.Draft = draft
	draft.StageName = resumed.NextStage
	draft.BaseRevision = resumed.Revision
	draft.Files[0] = bc.SourceFile{Path: "Cases.sysml", Contents: "package Cases { part reviewer : Example::Developer; }"}
	run("approved")
}
