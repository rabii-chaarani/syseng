//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDarwinEngineerReviewScenarioDecisionTransport(t *testing.T) {
	engineer := contracts.AuthenticatedCaller{PrincipalId: "codec-engineer", ProjectId: "codec-project", Role: contracts.CallerRoleEngineer}
	ordinary := contracts.DecideReviewOffer{OfferId: "offer-7", DraftId: "draft-2", Choice: dc.UC01DecisionApprove}
	withTerms := ordinary
	withTerms.ScenarioDecision = &contracts.UC01ProtectedScenarioDecision{Agreed: true, ReviewedTerms: contracts.UC01ProtectedScenarioTerms{
		Revision: contracts.UC01RevisionBinding{StageName: "Behaviour", RevisionKey: "working-2", Fingerprint: "sha256:rev"},
		Scenario: contracts.SimulationRequest{ScenarioName: "Example::Walk"}, BaseSnapshotId: "base-1",
		ModelEntry: "model/entry.sysml", OverlaySnapshotId: "overlay-2", ClosureFingerprint: "sha256:closure",
		BoundInputs: "{\n \"flag\" : true\n}", ExpectedBehaviour: "observes done",
	}}
	t.Run("default-off", func(t *testing.T) {
		ctx, socket, callers, observed := startScenarioCodecSocket(t, "")
		callers <- identityResult{caller: engineer}
		receipt, err := broker.RequestUnixEngineerReview(ctx, socket, withTerms)
		if err == nil || err.Error() != "engineer review ingress refused: channel is unavailable to this peer" || receipt.Outcome != "" {
			t.Fatalf("disabled protected decision returned %+v, %v", receipt, err)
		}
		assertNoScenarioCodecDispatch(t, observed)
	})
	t.Run("enabled", func(t *testing.T) {
		ctx, socket, callers, observed := startScenarioCodecSocket(t, "1")
		declined := withTerms
		decision := *declined.ScenarioDecision
		decision.Agreed = false
		declined.ScenarioDecision = &decision
		declined.Choice = dc.UC01DecisionWithhold
		different := withTerms
		mismatched := *different.ScenarioDecision
		mismatched.ReviewedTerms.ClosureFingerprint = "sha256:different"
		different.ScenarioDecision = &mismatched

		for _, scenario := range []struct {
			name    string
			command contracts.ReviewCommand
		}{
			{"ordinary decision", ordinary},
			{"explicit agreement", withTerms},
			{"explicit nonagreement", declined},
			{"well-formed mismatch reaches controlled peer", different},
			{"offer", contracts.ReadReviewOffer{StageName: "Behaviour"}},
			{"reopen", contracts.ReopenApprovedStage{ApprovedRevision: withTerms.ScenarioDecision.ReviewedTerms.Revision}},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				callers <- identityResult{caller: engineer}
				receipt, err := broker.RequestUnixEngineerReview(ctx, socket, scenario.command)
				if err != nil {
					assertNoScenarioCodecDispatch(t, observed)
				}
				if err != nil || receipt.Outcome != contracts.UC01OutcomeUnavailable || receipt.Reason != "controlled codec peer" {
					t.Fatalf("typed review did not reach its peer: receipt=%+v err=%v", receipt, err)
				}
				got := awaitStartup(t, ctx, observed)
				if got.caller != engineer || !reflect.DeepEqual(got.command, scenario.command) {
					t.Fatalf("peer received caller=%+v command=%+v, want %+v %+v", got.caller, got.command, engineer, scenario.command)
				}
				assertNoScenarioCodecDispatch(t, observed)
			})
		}

		valid, err := json.Marshal(withTerms)
		if err != nil {
			t.Fatal(err)
		}
		optionalItem, err := json.Marshal(withTerms.ScenarioDecision)
		if err != nil {
			t.Fatal(err)
		}
		inputString, err := json.Marshal(withTerms.ScenarioDecision.ReviewedTerms.BoundInputs)
		if err != nil {
			t.Fatal(err)
		}
		for _, malformed := range []struct{ name, mask, replacement string }{
			{"null optional item", `"scenarioDecision":` + string(optionalItem), `"scenarioDecision":null`},
			{"missing explicit boolean", "\"agreed\":true,", ""},
			{"null explicit boolean", "\"agreed\":true", "\"agreed\":null"},
			{"string boolean", "\"agreed\":true", "\"agreed\":\"true\""},
			{"numeric boolean", `"agreed":true`, `"agreed":1`},
			{"missing reviewed terms", string(optionalItem), `{"agreed":true}`},
			{"duplicate optional field", `"scenarioDecision":`, `"scenarioDecision":null,"scenarioDecision":`},
			{"duplicate reviewed terms", `"reviewedTerms":`, `"reviewedTerms":null,"reviewedTerms":`},
			{"duplicate term", `"baseSnapshotId":`, `"baseSnapshotId":"old","baseSnapshotId":`},
			{"missing required term", `"baseSnapshotId":"base-1",`, ""},
			{"missing nested revision member", `,"fingerprint":"sha256:rev"`, ""},
			{"duplicate scenario name", `"scenarioName":`, `"scenarioName":"old","scenarioName":`},
			{"invalid nested scenario type", `"scenario":{"scenarioName":"Example::Walk"}`, `"scenario":false`},
			{"ambiguous duplicate boolean", "\"agreed\":true", "\"agreed\":true,\"agreed\":false"},
			{"case alias for optional field", "\"scenarioDecision\"", "\"ScenarioDecision\""},
			{"case alias for requested terms", "\"reviewedTerms\"", "\"ReviewedTerms\""},
			{"unknown nested term", "\"baseSnapshotId\":", "\"authToken\":\"invalid\",\"baseSnapshotId\":"},
			{"null scalar term", "\"baseSnapshotId\":\"base-1\"", "\"baseSnapshotId\":null"},
			{"duplicate nested revision key", "\"revisionKey\":\"working-2\"", "\"revisionKey\":\"silent-first\",\"revisionKey\":\"working-2\""},
			{"case alias for scenario name", "\"scenarioName\"", "\"ScenarioName\""},
			{"inputs cannot be a JSON array", `"boundInputs":` + string(inputString), `"boundInputs":[]`},
		} {
			t.Run(malformed.name, func(t *testing.T) {
				if strings.Count(string(valid), malformed.mask) != 1 {
					t.Fatal("malformed fixture does not change exactly one location")
				}
				request := strings.Replace(string(valid), malformed.mask, malformed.replacement, 1)
				payload := json.RawMessage("{\"operation\":\"decide\",\"request\":" + request + "}")
				callers <- identityResult{caller: engineer}
				reply := exchangeIPC(t, ctx, socket, ipcEngineerReview, payload)
				if reply.Error == "" {
					t.Fatal("malformed optional decision was accepted")
				}
				assertNoScenarioCodecDispatch(t, observed)
			})
		}
		t.Run("duplicate envelope fields", func(t *testing.T) {
			callers <- identityResult{caller: engineer}
			raw := json.RawMessage(`{"operation":"offer","operation":"decide","request":` + string(valid) + "}")
			reply := exchangeIPC(t, ctx, socket, ipcEngineerReview, raw)
			if reply.Error == "" {
				t.Fatal("ambiguous optional decision envelope was accepted")
			}
			assertNoScenarioCodecDispatch(t, observed)
		})
		t.Run("trailing payload value", func(t *testing.T) {
			checkScenarioCodecTrailingValue(t, ctx, socket, engineer, valid, observed)
		})
	})
}

func checkScenarioCodecTrailingValue(t *testing.T, ctx context.Context, socket string,
	engineer contracts.AuthenticatedCaller, valid json.RawMessage, observed <-chan engineerReviewObservation) {
	t.Helper()
	envelope := `{"operation":"decide","request":` + string(valid) + "}"
	payload := envelope + " {}"
	// The native JSON client cannot encode two values as a single payload. Exercise the actual
	// registered decoder entry and send malformed wire bytes separately.
	var handlers broker.UnixHandlers
	calls := 0
	handlers.SetEngineerReviewHandler(func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		calls++
		return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeUnavailable}, nil
	})
	if _, err := handlers.EngineerReview(ctx, engineer, json.RawMessage(payload)); err == nil || calls != 0 {
		t.Fatalf("trailing decoder payload err=%v; peer calls=%d", err, calls)
	}

	var dialer net.Dialer
	connection, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	stop := context.AfterFunc(ctx, func() { _ = connection.Close() })
	defer stop()
	if _, err := io.WriteString(connection, `{"channel":"engineer.review","payload":`+payload+"}\n"); err != nil {
		t.Fatal(err)
	}
	var wire ipcReply
	if err := json.NewDecoder(connection).Decode(&wire); err != nil || wire.Error != "invalid Unix request" {
		t.Fatalf("trailing native payload returned %+v, %v", wire, err)
	}
	assertNoScenarioCodecDispatch(t, observed)
}

func startScenarioCodecSocket(t *testing.T, flag string) (context.Context, string, chan<- identityResult, <-chan engineerReviewObservation) {
	t.Helper()
	t.Setenv(reviewStartupFlag, flag)
	if flag == "" {
		if err := os.Unsetenv(reviewStartupFlag); err != nil {
			t.Fatal(err)
		}
	}
	dir, err := os.MkdirTemp("/tmp", "sx-decision-")
	if err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "b.sock")
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	identities := make(chan identityResult, 1)
	observed := make(chan engineerReviewObservation, 16)
	var handlers broker.UnixHandlers
	handlers.SetEngineerReviewHandler(func(ctx context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		observed <- engineerReviewObservation{ctx: ctx, caller: caller, command: command}
		return contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeUnavailable, Reason: "controlled codec peer"}, nil
	})
	done := make(chan error, 1)
	go func() {
		done <- broker.ServeUnix(ctx, socket, startupKernelIdentity(identities), handlers)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Error(err)
			}
		case <-time.After(time.Second):
			t.Error("engineer review listener did not stop")
		}
		_ = os.RemoveAll(dir)
	})
	waitForSocket(t, ctx, socket)
	return ctx, socket, identities, observed
}

func assertNoScenarioCodecDispatch(t *testing.T, observed <-chan engineerReviewObservation) {
	t.Helper()
	select {
	case got := <-observed:
		t.Fatalf("unexpected review dispatch: %+v", got)
	default:
	}
}
