package agentHostProfile_test

import (
	"context"
	"errors"
	"net"
	"testing"

	host "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestHostOutageRequiresFreshEvidence(t *testing.T) {
	for _, profile := range []string{"codex-desktop", "codex-cli", "claude-code"} {
		t.Run(profile, func(t *testing.T) {
			wire := profileWire(t, profile, func(context.Context) (net.Conn, error) { return nil, errors.New("offline") })
			caller := contracts.AuthenticatedCaller{PrincipalId: "observed", ProjectId: "protected", Role: contracts.CallerRoleAgent}
			var previous host.OutageEvidence
			reads := 0
			observed, err := wire.WithOutageEvidence(caller, func(ctx context.Context, a contracts.AgentAttempt) (host.OutageEvidence, error) {
				reads++
				if a.Caller != caller || a.ProfileId != profile || a.ActualRoute != "shell" || a.Operation != sourceTool || a.RequestFingerprint == nil || *a.RequestFingerprint != sourcePin {
					t.Fatalf("unexpected evidence request %+v", a)
				}
				current := host.OutageEvidence{Attempt: a, PolicyRevision: "r1", Workflow: "source", UnavailableTool: sourceTool}
				switch reads {
				case 1:
					previous = current
				case 2:
					return previous, nil
				case 3:
					current.Attempt.Caller.ProjectId = "another"
				case 4:
					current.Attempt.ActualRoute = "other"
				case 5:
					*current.Attempt.RequestFingerprint = "modified"
				case 6:
					current.PolicyRevision = " "
				case 7:
					current.Workflow = ""
				case 8:
					return current, errors.New("evidence offline")
				case 9:
					current.UnavailableTool = ""
				}
				return current, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for i := 1; i <= 10; i++ {
				report, err := observed.Observe(t.Context(), sourceCapture(int64(i), "shell"))
				want := unresolved
				if i == 1 || i == 10 {
					want = "unavailable tool: " + sourceTool
				}
				if report.Decision != want || report.AttemptId == "" || report.EffectOutcomes == nil || len(report.EffectOutcomes) != 0 || err != nil || reads != i {
					t.Fatalf("attempt %d returned %+v (%v), expected %s after %d fresh reads, got %d", i, report, err, want, i, reads)
				}
			}
		})
	}
}

func TestHostOutagePreservesCancellationAndUncertainDelivery(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	wire := profileWire(t, "codex-cli", func(context.Context) (net.Conn, error) { cancel(); return nil, context.Canceled })
	if r, err := wire.Observe(ctx, sourceCapture(1, "shell")); !errors.Is(err, context.Canceled) || r.AttemptId != "" {
		t.Fatalf("canceled observation became %+v, %v", r, err)
	}
	wire = profileWire(t, "codex-cli", func(context.Context) (net.Conn, error) {
		client, server := net.Pipe()
		server.Close()
		return client, nil
	})
	if r, err := wire.Observe(t.Context(), sourceCapture(2, "shell")); err == nil || r.AttemptId != "" {
		t.Fatalf("broken connection became %+v, %v", r, err)
	}
}
