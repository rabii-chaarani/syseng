package codeevidence

import (
	"reflect"
	"slices"
	"testing"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRetainImpactTerminalKeepsTraceAndChangeEvidenceSeparate(t *testing.T) {
	path := codecontracts.ImpactPath{
		Effect: "B", Nodes: modelvalue.Nonempty[string]{"A", "B"}, RelationIds: modelvalue.List[string]{"ab"},
	}
	for _, test := range []struct {
		name           string
		trace          codecontracts.ImpactReport
		changeEvidence []string
		wantState      string
		wantIncomplete bool
		wantRelations  modelvalue.List[string]
	}{
		{
			name: "empty", wantState: "completeReported",
			wantRelations: modelvalue.List[string]{},
		},
		{
			name:      "complete",
			trace:     codecontracts.ImpactReport{Direct: modelvalue.List[string]{"A"}, Downstream: modelvalue.List[codecontracts.ImpactPath]{path}},
			wantState: "completeReported", wantRelations: modelvalue.List[string]{},
		},
		{
			name:           "complete trace with unresolved change evidence",
			trace:          codecontracts.ImpactReport{Direct: modelvalue.List[string]{"A"}, Downstream: modelvalue.List[codecontracts.ImpactPath]{path}},
			changeEvidence: []string{"change delta evidence unavailable"}, wantState: "partialReported", wantIncomplete: true,
			wantRelations: modelvalue.List[string]{"change delta evidence unavailable"},
		},
		{
			name:      "trace only",
			trace:     codecontracts.ImpactReport{Direct: modelvalue.List[string]{"A"}, Downstream: modelvalue.List[codecontracts.ImpactPath]{path}, UnresolvedRelations: modelvalue.List[string]{"unknown relation"}, Incomplete: true},
			wantState: "partialReported", wantIncomplete: true,
			wantRelations: modelvalue.List[string]{"unknown relation"},
		},
		{
			name:           "combined gaps",
			trace:          codecontracts.ImpactReport{Direct: modelvalue.List[string]{"A"}, Downstream: modelvalue.List[codecontracts.ImpactPath]{path}, UnresolvedRelations: modelvalue.List[string]{"unknown relation"}, Incomplete: true},
			changeEvidence: []string{"change delta evidence unavailable"}, wantState: "partialReported", wantIncomplete: true,
			wantRelations: modelvalue.List[string]{"unknown relation", "change delta evidence unavailable"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			terminal := retainImpactTerminal(test.trace, test.changeEvidence)
			if terminal.state != test.wantState {
				t.Fatalf("terminal state = %q, want %q", terminal.state, test.wantState)
			}
			if !reflect.DeepEqual(terminal.assessment.trace, test.trace) {
				t.Fatalf("retained trace = %+v, want exact trace %+v", terminal.assessment.trace, test.trace)
			}
			if !reflect.DeepEqual(terminal.assessment.unresolvedChangeEvidence, test.changeEvidence) {
				t.Fatalf("retained change evidence = %v, want %v", terminal.assessment.unresolvedChangeEvidence, test.changeEvidence)
			}
			if terminal.assessment.incomplete != test.wantIncomplete {
				t.Fatalf("assessment incomplete = %t, want %t", terminal.assessment.incomplete, test.wantIncomplete)
			}
			reply := terminal.publicReply()
			if reply.Incomplete != test.wantIncomplete || !slices.Equal(reply.UnresolvedRelations, test.wantRelations) {
				t.Fatalf("terminal reply = %+v, want incomplete=%t relations=%v", reply, test.wantIncomplete, test.wantRelations)
			}
			if !reflect.DeepEqual(reply.Direct, test.trace.Direct) || !reflect.DeepEqual(reply.Downstream, test.trace.Downstream) {
				t.Fatalf("terminal reply lost supported trace impacts: %+v", reply)
			}
		})
	}
}

func TestRetainImpactTerminalClonesChangeEvidenceAndIsolatesReplyProjection(t *testing.T) {
	trace := codecontracts.ImpactReport{
		Direct:              modelvalue.List[string]{"A"},
		UnresolvedRelations: modelvalue.List[string]{"shared gap", "trace gap"},
		Incomplete:          true,
	}
	changeEvidence := []string{"shared gap", " delta gap ", "delta gap", "delta gap"}
	terminal := retainImpactTerminal(trace, changeEvidence)
	changeEvidence[0] = "mutated input"

	wantEvidence := []string{"shared gap", " delta gap ", "delta gap", "delta gap"}
	if !slices.Equal(terminal.assessment.unresolvedChangeEvidence, wantEvidence) {
		t.Fatalf("retained change evidence = %q, want exact copy %q", terminal.assessment.unresolvedChangeEvidence, wantEvidence)
	}
	reply := terminal.publicReply()
	if !slices.Equal(reply.UnresolvedRelations, []string{"shared gap", "trace gap", "delta gap"}) {
		t.Fatalf("public gap projection = %q, want deduplicated gaps", reply.UnresolvedRelations)
	}
	reply.UnresolvedRelations[0] = "mutated reply"
	if !reflect.DeepEqual(terminal.assessment.trace, trace) || !slices.Equal(terminal.assessment.unresolvedChangeEvidence, wantEvidence) {
		t.Fatalf("public projection changed retained assessment: %+v", terminal.assessment)
	}
}

func TestRetainImpactTerminalStartsFreshClarification(t *testing.T) {
	previous := retainImpactTerminal(codecontracts.ImpactReport{
		Direct: modelvalue.List[string]{"A"}, UnresolvedRelations: modelvalue.List[string]{"old trace gap"}, Incomplete: true,
	}, []string{"old delta gap"})
	clarifiedTrace := codecontracts.ImpactReport{Direct: modelvalue.List[string]{"X"}}
	clarified := retainImpactTerminal(clarifiedTrace, nil)
	if clarified.state != "completeReported" || clarified.assessment.incomplete ||
		!reflect.DeepEqual(clarified.assessment.trace, clarifiedTrace) || len(clarified.assessment.unresolvedChangeEvidence) != 0 {
		t.Fatalf("fresh clarification retained prior evidence: %+v", clarified)
	}
	if reply := clarified.publicReply(); !reflect.DeepEqual(reply.Direct, modelvalue.List[string]{"X"}) || reply.Incomplete || len(reply.UnresolvedRelations) != 0 {
		t.Fatalf("fresh clarification reply = %+v", reply)
	}
	if reply := previous.publicReply(); !reply.Incomplete ||
		!reflect.DeepEqual(reply.UnresolvedRelations, modelvalue.List[string]{"old trace gap", "old delta gap"}) {
		t.Fatalf("clarification changed prior retained values: %+v", reply)
	}
}
