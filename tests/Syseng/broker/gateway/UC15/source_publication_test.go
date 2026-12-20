package verification_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	sourceInvocation = "gateway-source-42"
	sourceTool       = "syseng_generate_source"
	scopedReplyJSON  = `{"files":[{"path":"fixture.go","contents":"package fixture\n"}],"replyLanguage":"Go","returnedFiles":["fixture.go"],"remainingImplementation":[],"affectedParts":[],"unresolvedDependencies":[],"blockers":[],"incomplete":false}`
)

type scopedFence func(context.Context, contracts.AgentAttempt, func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error)

func (f scopedFence) WithCurrentPolicy(ctx context.Context, attempt contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
	return f(ctx, attempt, use)
}

func fixturePublication(t *testing.T, available func() bool) (*operationgateway.OperationGateway, contracts.AgentDispatch, brokercontracts.StoredAttemptPolicy, <-chan *brokercontracts.RecordSelection) {
	t.Helper()
	attempt := agentAttempt("host-native-id-2", sourceTool)
	fingerprint := "independently-bound-source-call"
	attempt.Operation, attempt.RequestFingerprint = sourceTool, &fingerprint
	request := contracts.GenerateSource{Model: contracts.ModelSelection{SnapshotKey: "snapshot-a", ModelEntry: "model/client.sysml"}, TargetLanguage: "Go"}
	policy := storedPolicy(attempt, true)
	policy.RequiredTool = sourceTool
	gateway, _, _, reads := ownerFor(t, attempt, &brokercontracts.ProjectRecordsResult{Policy: &policy}, true)
	gateway.ToolAvailable = func(_ context.Context, tool string) (bool, error) { return available() && tool == sourceTool, nil }
	gateway.BindAgentCall = func(call contracts.AgentCall) (string, string, error) {
		if !reflect.DeepEqual(call, request) {
			return "", "", errors.New("unexpected source call")
		}
		return sourceTool, fingerprint, nil
	}
	return gateway, contracts.AgentDispatch{Attempt: attempt, Request: request}, policy, reads
}

func stageSourceReply() *brokercontracts.StagedWorkflowResult {
	canonical := `{"invocationId":"gateway-source-42","reply":` + scopedReplyJSON + "}"
	language := "Go"
	return &brokercontracts.StagedWorkflowResult{
		Reply: contracts.SourceGenerationReply{
			Files:         []brokercontracts.SourceFile{{Path: "fixture.go", Contents: "package fixture\n"}},
			ReplyLanguage: &language, ReturnedFiles: []string{"fixture.go"},
		},
		Effects: []brokercontracts.StagedEffect{{
			EffectId: "publishReply:" + sourceInvocation, Kind: brokercontracts.EffectKindPublishReply,
			Target: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(canonical))),
		}},
	}
}

func admitSourceReply(t *testing.T, available func() bool) (*operationgateway.SourcePublication, contracts.AgentAttempt, brokercontracts.StoredAttemptPolicy) {
	t.Helper()
	gateway, dispatch, policy, reads := fixturePublication(t, available)
	admitted, report, err := gateway.AdmitSourcePublication(t.Context(), dispatch.Attempt, dispatch, sourceInvocation)
	if err != nil || admitted == nil || report.Decision != "passed" || report.AttemptId != dispatch.Attempt.AttemptId || len(report.EffectOutcomes) != 0 {
		t.Fatalf("source admission = %v, report %#v, error %v", admitted, report, err)
	}
	assertPolicySelection(t, <-reads, dispatch.Attempt)
	return admitted, dispatch.Attempt, policy
}

func TestUC05GatewayPublishesExactReplyOnceInsideCurrentFence(t *testing.T) {
	admitted, attempt, current := admitSourceReply(t, func() bool { return true })
	current.PolicyRevision = "policy-2"
	var inFence atomic.Bool
	fence := scopedFence(func(ctx context.Context, actual contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
		if !reflect.DeepEqual(actual, attempt) {
			return false, errors.New("fence called for the wrong attempt")
		}
		inFence.Store(true)
		defer inFence.Store(false)
		return true, use(ctx, current)
	})

	type result struct {
		outcome string
		err     error
	}
	firstDone, secondDone := make(chan result, 1), make(chan result, 1)
	entered, finish := make(chan struct{}), make(chan struct{})
	defer close(finish)
	var writes atomic.Int32
	staged := stageSourceReply()
	writer := func(ctx context.Context, payload []byte) error {
		if ctx.Err() != nil || !inFence.Load() || string(payload) != scopedReplyJSON || writes.Add(1) != 1 {
			return errors.New("write missed the exact policy fence, reply, or use")
		}
		close(entered)
		<-finish
		return nil
	}
	go func() {
		outcome, err := admitted.Publish(t.Context(), staged, fence, writer)
		firstDone <- result{outcome, err}
	}()
	select {
	case <-entered:
	case got := <-firstDone:
		t.Fatalf("publication ended before guarded write: %+v", got)
	case <-time.After(5 * time.Second):
		t.Fatal("publication did not reach its guarded writer")
	}
	copied := *admitted
	go func() {
		outcome, err := copied.Publish(t.Context(), staged, fence, forbiddenSourceWrite)
		secondDone <- result{outcome, err}
	}()
	select {
	case got := <-secondDone:
		if got.err == nil || got.outcome == "effect produced" {
			t.Fatalf("concurrent duplicate succeeded: %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("duplicate use did not retire during pending write")
	}
	finish <- struct{}{}
	got := <-firstDone
	if got.err != nil || got.outcome != "effect produced" || writes.Load() != 1 || inFence.Load() {
		t.Fatalf("unexpected guarded publication result: %+v", got)
	}
}

func forbiddenSourceWrite(context.Context, []byte) error {
	return errors.New("unexpected source reply write")
}

func TestUC05GatewayStalePolicyAndWrongReplySuppressPublication(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		amend                   func(*brokercontracts.StoredAttemptPolicy)
		notFound, toolWithdrawn bool
	}{
		{name: "wrong attempt", amend: func(p *brokercontracts.StoredAttemptPolicy) { p.AttemptId = "old" }},
		{name: "forbidden step", amend: func(p *brokercontracts.StoredAttemptPolicy) { p.StepPermits = false }},
		{name: "changed step", amend: func(p *brokercontracts.StoredAttemptPolicy) { p.Step = "different" }},
		{name: "tool withdrawn", toolWithdrawn: true},
		{name: "policy withdrawn", notFound: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ready := true
			admitted, _, current := admitSourceReply(t, func() bool { return ready })
			ready = !tc.toolWithdrawn
			if tc.amend != nil {
				tc.amend(&current)
			}
			fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
				if tc.notFound {
					return false, nil
				}
				return true, use(ctx, current)
			})
			if outcome, err := admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); outcome != "stale pass" || err != nil {
				t.Fatalf("publication %q, %v, want stale pass", outcome, err)
			}
			if _, err := admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); err == nil {
				t.Fatal("refused publication remained available for reuse")
			}
		})
	}
	t.Run("changed typed bytes before checking policy", func(t *testing.T) {
		admitted, _, _ := admitSourceReply(t, func() bool { return true })
		staged := stageSourceReply()
		reply := staged.Reply.(contracts.SourceGenerationReply)
		reply.Files[0].Contents = "different contents"
		staged.Reply = reply
		fence := scopedFence(func(context.Context, contracts.AgentAttempt, func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
			return false, errors.New("changed bytes reached the policy fence")
		})
		if outcome, err := admitted.Publish(t.Context(), staged, fence, forbiddenSourceWrite); outcome != "independent denial" || err != nil {
			t.Fatalf("changed bytes publication = %q, %v", outcome, err)
		}
	})
}

func TestUC05GatewayPublicationDistinguishesWriteAndFenceErrors(t *testing.T) {
	nativeError := errors.New("partial protected write")
	acquireError := errors.New("policy connection unavailable")
	releaseError := errors.New("fence cleanup response unavailable")
	for _, tc := range []struct {
		name                                      string
		acquireErr, writeErr, releaseErr, wantErr error
		wantOutcome                               string
		wantWrites                                int
	}{
		{name: "policy acquisition", acquireErr: acquireError, wantErr: acquireError},
		{name: "uncertain write", writeErr: nativeError, wantErr: nativeError, wantWrites: 1},
		{name: "confirmed write before fence cleanup failure", releaseErr: releaseError, wantErr: releaseError, wantOutcome: "effect produced", wantWrites: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admitted, _, current := admitSourceReply(t, func() bool { return true })
			fence := scopedFence(func(ctx context.Context, _ contracts.AgentAttempt, use func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
				if tc.acquireErr != nil {
					return false, tc.acquireErr
				}
				if err := use(ctx, current); err != nil {
					return true, err
				}
				return true, tc.releaseErr
			})
			count := 0
			write := func(context.Context, []byte) error { count++; return tc.writeErr }
			outcome, err := admitted.Publish(t.Context(), stageSourceReply(), fence, write)
			if count != tc.wantWrites || outcome != tc.wantOutcome || !errors.Is(err, tc.wantErr) {
				t.Fatalf("outcome %q, error %v, writes %d", outcome, err, count)
			}
			if _, err = admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); err == nil {
				t.Fatal("retry reused retired publication")
			}
		})
	}
}

func TestUC05GatewayPublicationRejectsUnmatchedAndCanceledAttempts(t *testing.T) {
	t.Run("independent caller mismatch", func(t *testing.T) {
		gateway, dispatch, _, reads := fixturePublication(t, func() bool { return true })
		observed := dispatch.Attempt
		observed.Caller.PrincipalId = "different-agent"
		admitted, report, err := gateway.AdmitSourcePublication(t.Context(), observed, dispatch, sourceInvocation)
		if err != nil || admitted != nil || report.Decision != "applicable approved workflow unresolved" || len(reads) != 0 {
			t.Fatalf("mismatch admission %v, report %#v, error %v, reads %d", admitted, report, err, len(reads))
		}
	})
	t.Run("canceled before effect", func(t *testing.T) {
		admitted, _, _ := admitSourceReply(t, func() bool { return true })
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		fence := scopedFence(func(context.Context, contracts.AgentAttempt, func(context.Context, brokercontracts.StoredAttemptPolicy) error) (bool, error) {
			return false, errors.New("canceled publication reached its policy fence")
		})
		if outcome, err := admitted.Publish(ctx, stageSourceReply(), fence, forbiddenSourceWrite); outcome != "" || !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled publication %q, %v", outcome, err)
		}
		if _, err := admitted.Publish(t.Context(), stageSourceReply(), fence, forbiddenSourceWrite); err == nil {
			t.Fatal("canceled publication remained available for reuse")
		}
	})
}
