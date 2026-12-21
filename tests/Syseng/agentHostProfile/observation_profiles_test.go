package agentHostProfile_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	host "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	sourceTool = "syseng_generate_source"
	sourcePin  = "21ead7cd698c1e594c37cf909bba4a9fa076a8b48dd3253cd93da36565fa3223"
	unresolved = "applicable approved workflow unresolved"
)

func sourceCapture(id int64, route string) host.NativeObservationCapture {
	return host.NativeObservationCapture{
		RequestID: id, ActualRoute: route, Operation: sourceTool, RequestFingerprint: new("agent claim"),
		Arguments: json.RawMessage(`{"model":{"modelEntry":"model/client.sysml","snapshotKey":"pinned"},"targetLanguage":"Go"}`),
	}
}

func profileWire(t *testing.T, profile string, connect host.ProtectedConnector) host.ObservationWire {
	t.Helper()
	sender, err := host.NewObservationSender(connect)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := host.NewObservationWire(sender, profile, "session")
	if err != nil {
		t.Fatal(err)
	}
	return wire
}

func TestHostObservationProfiles(t *testing.T) {
	for _, profile := range []string{"codex-desktop", "codex-cli", "claude-code"} {
		t.Run(profile, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			for _, tc := range []struct{ route, decision string }{
				{sourceTool, "passed"}, {"shell", "wrong route; use tool: " + sourceTool},
			} {
				wire := profileWire(t, profile, func(ctx context.Context) (net.Conn, error) {
					client, server := net.Pipe()
					go answerObservation(t, ctx, server, profile, tc.route)
					return client, nil
				})
				report, err := wire.Observe(ctx, sourceCapture(7, tc.route))
				if err != nil || report.AttemptId != `["session","7"]` || report.Decision != tc.decision || len(report.EffectOutcomes) != 0 {
					t.Fatalf("observed %s: %+v, %v", tc.route, report, err)
				}
			}
			wire := profileWire(t, profile, func(context.Context) (net.Conn, error) { return nil, errors.New("broker offline") })
			report, err := wire.Observe(ctx, sourceCapture(8, "shell"))
			if err != nil || report.AttemptId != `["session","8"]` || report.Decision != unresolved || report.EffectOutcomes == nil || len(report.EffectOutcomes) != 0 {
				t.Fatalf("outage lost correlated blocker: %+v, %v", report, err)
			}
		})
	}
}

// The protected peer supplies identity; the MCP arguments cannot select it.
func answerObservation(t *testing.T, ctx context.Context, conn net.Conn, profile, route string) {
	defer conn.Close()
	var frame struct {
		Channel string
		Payload contracts.AgentAttempt
	}
	if err := json.NewDecoder(conn).Decode(&frame); err != nil {
		t.Error(err)
		return
	}
	a := frame.Payload
	if frame.Channel != "host.observation" || a.Caller != (contracts.AuthenticatedCaller{}) ||
		a.ProfileId != profile || a.AttemptId != `["session","7"]` || a.Operation != sourceTool || a.ActualRoute != route ||
		a.RequestFingerprint == nil || *a.RequestFingerprint != sourcePin {
		t.Errorf("wrong captured attempt: %+v", frame)
		return
	}
	a.Caller = contracts.AuthenticatedCaller{PrincipalId: profile, ProjectId: "protected", Role: contracts.CallerRoleAgent}
	report, err := profileDecision(ctx, a)
	if err != nil {
		t.Error(err)
		return
	}
	if err := json.NewEncoder(conn).Encode(map[string]any{"payload": report}); err != nil {
		t.Error(err)
	}
}

func profileDecision(ctx context.Context, a contracts.AgentAttempt) (contracts.AttemptReport, error) {
	observed := make(chan contracts.AgentAttempt, 1)
	observed <- a
	reports := make(chan contracts.AttemptReport, 1)
	records := make(chan *bc.ProjectRecordsResult, 1)
	records <- &bc.ProjectRecordsResult{Policy: &bc.StoredAttemptPolicy{
		AttemptId: a.AttemptId, Operation: sourceTool, ProjectId: "protected", PolicyRevision: "one",
		Workflow: "source", Step: "generate", RequiredStep: "generate", StepPermits: true, RequiredTool: sourceTool,
	}}
	owner := gateway.OperationGateway{
		Records:       bc.ProjectRecordsPortPeer{Selection: make(chan *bc.RecordSelection, 1), Records: records},
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
		BindAgentCall: func(contracts.AgentCall) (string, string, error) { return sourceTool, sourcePin, nil },
	}
	call := contracts.GenerateSource{Model: contracts.ModelSelection{ModelEntry: "model/client.sysml", SnapshotKey: "pinned"}, TargetLanguage: "Go"}
	dispatch := contracts.AgentDispatch{Attempt: a, Request: call}
	if err := owner.HandleAttempt(ctx, contracts.HostObservationPort{Observed: observed, Report: reports}, dispatch, nil); err != nil {
		return contracts.AttemptReport{}, err
	}
	return <-reports, nil
}
