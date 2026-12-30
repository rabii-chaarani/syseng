package verification_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	gateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestNativeDraftSettlement(t *testing.T) {
	for _, variant := range []string{"authorized", "denied", "revision", "missing", "changed", "cancel", "lost", "tampered", "off"} {
		t.Run(variant, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_NATIVE_DESIGN", "1")
			t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "1")
			if variant == "off" {
				t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "0")
			}
			gate, d, policy, _ := designGate(t)
			call := d.Request.(api.DesignCall)
			call.Draft = &owner.DraftProposal{StageName: "Needs", BaseRevision: "and", Files: []bc.SourceFile{{Path: "model/draft.sysml", Contents: "package Draft {}"}}}
			d.Request = call
			gate.BindAgentCall = gateway.BindDesignDraft
			_, fp, err := gateway.BindDesignDraft(call)
			if err != nil {
				t.Fatal(err)
			}
			d.Attempt.RequestFingerprint = &fp
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			p, report, err := gate.AdmitDesignPublication(ctx, d.Attempt, d, designInvocation)
			if variant == "off" {
				if p != nil || err == nil {
					t.Fatal("disabled draft admitted")
				}
				return
			}
			if err != nil || p == nil || report.Decision != "passed" {
				t.Fatalf("admission %+v %v", report, err)
			}
			checks, writes := 0, 0
			fence := scopedFence(func(ctx context.Context, a api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
				checks++
				if a.AttemptId != d.Attempt.AttemptId || a.Caller != d.Attempt.Caller || a.RequestFingerprint == nil || *a.RequestFingerprint != fp {
					t.Fatal("changed attempt")
				}
				if checks == 2 {
					switch variant {
					case "revision":
						policy.PolicyRevision = "new"
					case "denied":
						policy.StepPermits = false
					case "missing":
						return false, nil
					}
				}
				return true, use(ctx, policy)
			})
			if variant == "changed" {
				call.Draft.Files[0].Contents = "package Other {}"
			}
			staged, write, err := p.SettleNativeDraft(ctx, call, fence, nil)
			if variant == "changed" {
				if err == nil || checks != 0 || staged != nil {
					t.Fatal("changed request reached owner")
				}
				return
			}
			if err != nil || staged == nil || write != bc.UC01DraftWriteDispositionNoAttempt || checks != 1 {
				t.Fatalf("wrong settlement %v %s %d", err, write, checks)
			}
			if _, _, err := p.SettleNativeDraft(ctx, call, fence, nil); err == nil || checks != 1 {
				t.Fatal("replayed edit")
			}
			if variant == "cancel" {
				cancel()
			}
			if variant == "tampered" {
				staged.Reply = api.DesignReply{Outcome: api.UC01OutcomeQuestion, Reason: "private"}
			}
			writer := func(_ context.Context, payload []byte) (gateway.SourceWriteDisposition, error) {
				writes++
				var reply api.DesignReply
				if checks != 2 || json.Unmarshal(payload, &reply) != nil || reply != (api.DesignReply{Outcome: api.UC01OutcomeUnavailable, Reason: "current draft preparation is unavailable"}) {
					t.Fatalf("unverified reply %s", payload)
				}
				if variant == "lost" {
					return gateway.SourceWriteDisposition{Attempted: true}, errors.New("lost write acknowledgement")
				}
				return gateway.SourceWriteDisposition{Attempted: true, Confirmed: true}, nil
			}
			outcome, err := p.PublishNative(ctx, staged, fence, writer)
			if _, retryErr := p.PublishNative(ctx, staged, fence, writer); retryErr == nil {
				t.Fatal("replayed reply")
			}
			switch variant {
			case "authorized":
				if writes != 1 || err != nil || outcome != "effect produced" {
					t.Fatalf("reply %d %v %s", writes, err, outcome)
				}
			case "lost":
				if writes != 1 || err == nil || outcome == "effect produced" || p.Evidence().Write.Confirmed {
					t.Fatal("uncertain write claimed or replayed")
				}
			default:
				if writes != 0 || outcome == "effect produced" {
					t.Fatalf("unexpected publication %d %s", writes, outcome)
				}
			}
		})
	}
}
