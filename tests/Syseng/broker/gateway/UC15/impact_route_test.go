package verification_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	host "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const impactTool = "syseng_assess_impact_with_evidence"

type impactRoute struct {
	inFence    bool
	variant    string
	head, base bc.EvidenceScope
	caller     api.AuthenticatedCaller
	exchanges  []bc.EvidenceExchange
	events     []string
	published  api.WorkflowReply
}

func (r *impactRoute) providers() broker.EvidenceProviders {
	return broker.EvidenceProviders{Scope: r.head, Resolve: r.resolve, Graph: r.graph, Observe: r.observe}
}

func (r *impactRoute) resolve(_ context.Context, c bc.RepositorySelectionResolutionCall) (bc.EvidenceScope, error) {
	r.events = append(r.events, "resolve "+c.SnapshotKey)
	r.exchanges = append(r.exchanges, c.Exchange)
	if c.Caller != r.caller {
		return bc.EvidenceScope{}, errors.New("caller mismatch")
	}
	switch c.SnapshotKey {
	case "selected":
		if r.variant == "other_head" {
			return r.base, nil
		}
		return r.head, nil
	case "previous":
		if r.variant == "missing_base" {
			return bc.EvidenceScope{}, errors.New("not registered")
		}
		return r.base, nil
	}
	return bc.EvidenceScope{}, errors.New("unregistered selection")
}

func (r *impactRoute) graph(_ context.Context, s bc.EvidenceScope) (bc.EvidenceScope, string, error) {
	r.events = append(r.events, "verify "+s.SnapshotId)
	return s, "graph-" + s.SnapshotId, nil
}

func (r *impactRoute) observe(_ context.Context, c bc.RepositoryEvidenceCall) (bc.RepositoryEvidenceResult, error) {
	if c.Exchange == nil || c.Scope != r.head || c.UseCaseId != "UC12" {
		return bc.RepositoryEvidenceResult{}, errors.New("unbound query")
	}
	r.exchanges = append(r.exchanges, *c.Exchange)
	result := bc.RepositoryEvidenceResult{Scope: c.Scope, Exchange: c.Exchange, GraphGeneration: new("graph-head")}
	switch q := c.Uc12.(type) {
	case bc.ReadImpactSnapshot:
		r.events = append(r.events, "lookup")
		result.Uc12 = bc.ImpactSnapshotObservation{}
		result.Dependencies = &bc.RepositoryEvidence{Elements: []string{"A", "B", "C", "Other"}, Relations: []bc.ImpactRelation{{Identity: "bc", Origin: "B", Affected: new("C")}}}
		if r.variant != "proposed" {
			result.Dependencies.Relations = append(result.Dependencies.Relations, bc.ImpactRelation{Identity: "ab", Origin: "A", Affected: new("B")})
		}
	case bc.CompareCompletedImpactChange:
		r.events = append(r.events, "compare")
		if q.Base != r.base {
			return bc.RepositoryEvidenceResult{}, errors.New("wrong base")
		}
		result.Uc12 = bc.CompletedImpactComparison{Base: r.base, BaseGraphGeneration: new("graph-base"), Delta: &bc.ObservedImpactDelta{ModifiedElements: []string{"A"}}}
	default:
		return bc.RepositoryEvidenceResult{}, errors.New("wrong request variant")
	}
	return result, nil
}

func TestUC12ProtectedImpact(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	t.Setenv("SYSENG_ENABLE_UC12_EVIDENCE", "1")
	for _, variant := range []string{"proposed", "completed", "inner_partial", "evidence_partial", "denied", "changed", "other_head", "missing_base", "cancelled", "retry"} {
		t.Run(variant, func(t *testing.T) {
			a := agentAttempt("setup", impactTool)
			r := impactRoute{variant: variant, head: bc.EvidenceScope{ProjectId: a.Caller.ProjectId, SnapshotId: "head"}, base: bc.EvidenceScope{ProjectId: a.Caller.ProjectId, SnapshotId: "base"}, caller: a.Caller}
			r.exercise(t)
		})
	}
}

func (r *impactRoute) exercise(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	q := api.AssessChangeImpactWithEvidenceCall{Repository: api.SnapshotSelection{SnapshotKey: "selected"}, Targets: []string{"A"}, Kind: api.ImpactChangeKindProposed, Proposal: &api.ProposedImpactFacts{}}
	switch r.variant {
	case "proposed":
		q.Proposal.AddedRelations = []api.ProposedImpactRelation{{Identity: "ab", Origin: "A", Affected: "B"}}
	case "completed", "missing_base":
		q.Kind = api.ImpactChangeKindCompleted
		q.Proposal = nil
		if r.variant == "completed" {
			q.Targets = nil
		}
		q.CompletedBase = &api.SnapshotSelection{SnapshotKey: "previous"}
	case "inner_partial":
		q.Targets = append(q.Targets, "unknown")
	case "evidence_partial":
		q.Proposal = nil
	}
	raw, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	observed := slices.Clone(raw)
	if r.variant == "changed" {
		q.Targets = []string{"Other"}
		observed, _ = json.Marshal(q)
	}
	settled := make(chan error, 1)
	server, err := adapter.NewCatalogServer(true, "claude-code", func(_ context.Context, id any, op string) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
		return r.bind(t, ctx, id, op, observed, settled)
	})
	if err != nil {
		t.Fatal(err)
	}
	clientSide, serverSide := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, serverSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "verification", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	got, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: impactTool, Arguments: json.RawMessage(raw)})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-settled:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if r.variant == "denied" || r.variant == "changed" || r.variant == "cancelled" {
		if err == nil || !got.IsError || got.StructuredContent != nil || r.published != nil {
			t.Fatalf("unapproved publication %v %v", err, got)
		}
		if r.variant == "cancelled" && !slices.Contains(r.events, "cancel reply") {
			t.Fatalf("unexpected cancellation: %v", r.events)
		}
		if r.variant == "changed" && len(r.events) != 0 {
			t.Fatalf("unmatched call reached provider %v", r.events)
		}
		if r.variant == "denied" && !slices.Equal(r.events, []string{"read", "resolve selected", "lookup", "verify head", "deny reply"}) {
			t.Fatalf("denial order %v", r.events)
		}
		return
	}
	if err != nil || got.IsError {
		t.Fatalf("protected dispatch: %v %v", err, got)
	}
	if r.variant == "other_head" || r.variant == "missing_base" {
		reply, ok := r.published.(api.ChangeImpactEvidenceReply)
		if !ok || !reply.Incomplete || reply.BaseSnapshotId != nil || len(reply.UnresolvedChangeEvidence) == 0 {
			t.Fatalf("missing selection gap: %+v", reply)
		}
		if r.variant == "other_head" {
			if reply.SnapshotId != nil || len(reply.Direct) != 0 || !slices.Equal(reply.UnresolvedTargets, []string{"A"}) || !slices.Equal(r.events, []string{"read", "resolve selected", "reply", "publish"}) {
				t.Fatalf("unexpected head use %+v events %v", reply, r.events)
			}
		} else if reply.SnapshotId == nil || *reply.SnapshotId != "head" || len(reply.Downstream) != 2 || slices.Contains(r.events, "compare") {
			t.Fatalf("base outage lost head: %+v %v", reply, r.events)
		}
		return
	}
	r.assertPublished(t, got, q)
	if r.variant == "retry" {
		previous := r.exchanges[0].InvocationId
		r.exchanges, r.events, r.published = nil, nil, nil
		next, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: impactTool, Arguments: json.RawMessage(raw)})
		if err != nil || next.IsError {
			t.Fatal("second MCP request failed", err)
		}
		select {
		case err = <-settled:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if err != nil || len(r.exchanges) == 0 || r.exchanges[0].InvocationId == previous {
			t.Fatal("invocation identity reused", err)
		}
		r.assertPublished(t, next, q)
	}
}

func (r *impactRoute) assertPublished(t *testing.T, got *mcp.CallToolResult, q api.AssessChangeImpactWithEvidenceCall) {
	t.Helper()
	want := []string{"read", "resolve selected", "lookup", "verify head", "reply", "publish"}
	if r.variant == "completed" {
		want = []string{"read", "resolve selected", "resolve previous", "lookup", "verify head", "compare", "verify head", "verify base", "reply", "publish"}
	}
	if !slices.Equal(want, r.events) {
		t.Fatalf("wrong effect order %v", r.events)
	}
	ids := map[string]bool{}
	for _, x := range r.exchanges {
		if x.InvocationId == "" || x.RequestId == "" || x.InvocationId != r.exchanges[0].InvocationId || ids[x.RequestId] {
			t.Fatalf("exchanges %+v", r.exchanges)
		}
		ids[x.RequestId] = true
	}
	reply, ok := r.published.(api.ChangeImpactEvidenceReply)
	if !ok || reply.Kind != q.Kind || reply.SnapshotId == nil || *reply.SnapshotId != "head" || len(reply.Downstream) != 2 || !slices.Equal(reply.Direct, []string{"A"}) {
		t.Fatalf("scope and effects %+v", reply)
	}
	if !slices.Equal(reply.Downstream[0].Nodes, []string{"A", "B"}) || !slices.Equal(reply.Downstream[0].RelationIds, []string{"ab"}) ||
		!slices.Equal(reply.Downstream[1].Nodes, []string{"A", "B", "C"}) || !slices.Equal(reply.Downstream[1].RelationIds, []string{"ab", "bc"}) {
		t.Fatalf("unverified path %+v", reply)
	}
	if (r.variant == "completed") != (reply.BaseSnapshotId != nil) || reply.BaseSnapshotId != nil && *reply.BaseSnapshotId != "base" {
		t.Fatal("lost base")
	}
	if r.variant == "proposed" && (reply.AppliedProposal == nil || !slices.Equal(reply.AppliedProposal.AddedRelations, q.Proposal.AddedRelations)) {
		t.Fatal("lost premise")
	}
	if reply.Incomplete != (r.variant == "inner_partial" || r.variant == "evidence_partial") || len(reply.UnresolvedRelations) > 0 {
		t.Fatalf("wrong completeness %+v", reply)
	}
	if r.variant == "inner_partial" && !slices.Equal(reply.UnresolvedTargets, []string{"unknown"}) {
		t.Fatal("target gap missing")
	}
	if r.variant == "evidence_partial" && !slices.Equal(reply.UnresolvedChangeEvidence, []string{"proposed dependency facts unavailable"}) {
		t.Fatal("wrong evidence gap")
	}
	body, _ := json.Marshal(reply)
	var expected any
	if json.Unmarshal(body, &expected) != nil || !reflect.DeepEqual(got.StructuredContent, expected) || len(got.Content) != 1 || got.Content[0].(*mcp.TextContent).Text != string(body) {
		t.Fatal("published reply differs from the retained result")
	}
}

// Capture the original bytes on the host lane before accepting the typed adapter dispatch.
func (r *impactRoute) bind(t *testing.T, ctx context.Context, id any, op string, raw []byte, done chan<- error) (api.AgentAttempt, api.AgentDispatchPortPeer, error) {
	client, server := net.Pipe()
	sender, err := host.NewObservationSender(func(context.Context) (net.Conn, error) { return client, nil })
	if err != nil {
		return api.AgentAttempt{}, api.AgentDispatchPortPeer{}, err
	}
	wire, err := host.NewObservationWire(sender, "claude-code", "session")
	if err != nil {
		return api.AgentAttempt{}, api.AgentDispatchPortPeer{}, err
	}
	observed := make(chan error, 1)
	go func() {
		_, err := wire.Observe(ctx, host.NativeObservationCapture{RequestID: id, ActualRoute: op, Operation: op, Arguments: raw})
		observed <- err
	}()
	var frame struct{ Payload api.AgentAttempt }
	_ = server.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewDecoder(server).Decode(&frame); err != nil {
		server.Close()
		return api.AgentAttempt{}, api.AgentDispatchPortPeer{}, err
	}
	a := frame.Payload
	a.Caller = r.caller
	dispatch := make(chan api.AgentDispatch)
	replies := make(chan api.WorkflowReply)
	go func() {
		defer close(replies)
		defer server.Close()
		select {
		case <-ctx.Done():
			done <- ctx.Err()
		case d := <-dispatch:
			report, err := r.run(t, ctx, a, d, replies)
			if sendErr := json.NewEncoder(server).Encode(map[string]any{"payload": report}); sendErr != nil {
				done <- sendErr
				return
			}
			if wireErr := <-observed; wireErr != nil {
				done <- wireErr
				return
			}
			done <- err
		}
	}()
	return a, api.AgentDispatchPortPeer{Dispatch: dispatch, Reply: replies}, nil
}

func (r *impactRoute) run(t *testing.T, ctx context.Context, a api.AgentAttempt, d api.AgentDispatch, replies chan<- api.WorkflowReply) (api.AttemptReport, error) {
	p := storedPolicy(a, true)
	p.RequiredTool = impactTool
	gate, h, reports, _ := ownerFor(t, a, &bc.ProjectRecordsResult{Policy: &p}, true)
	fence := scopedFence(func(ctx context.Context, current api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
		if current.AttemptId != a.AttemptId || current.Caller != r.caller {
			return false, errors.New("wrong admission")
		}
		policy := p
		if len(r.events) == 0 {
			r.events = append(r.events, "read")
		} else if r.variant == "cancelled" {
			r.events = append(r.events, "cancel reply")
			cancelled, stop := context.WithCancel(ctx)
			stop()
			ctx = cancelled
		} else if r.variant == "denied" {
			r.events = append(r.events, "deny reply")
			policy.StepPermits = false
		} else {
			r.events = append(r.events, "reply")
		}
		r.inFence = true
		defer func() { r.inFence = false }()
		return true, use(ctx, policy)
	})
	endpoint := broker.CatalogEndpoint{Enabled: true, Profile: a.ProfileId, Records: gate.Records, Policy: fence, ToolAvailable: func(context.Context, string) (bool, error) { return true, nil }}
	route, err := endpoint.EvidenceDispatcher(r.providers())
	if err != nil {
		return api.AttemptReport{}, err
	}
	err = route(ctx, h, d, func(fenced context.Context, v api.WorkflowReply) error {
		if !r.inFence {
			return errors.New("reply delivered outside the fence")
		}
		if r.published != nil {
			return fmt.Errorf("duplicate reply")
		}
		select {
		case <-fenced.Done():
			return fenced.Err()
		case replies <- v:
		}
		r.events = append(r.events, "publish")
		r.published = v
		return nil
	})
	select {
	case report := <-reports:
		return report, err
	default:
		return api.AttemptReport{}, errors.New("missing report")
	}
}
