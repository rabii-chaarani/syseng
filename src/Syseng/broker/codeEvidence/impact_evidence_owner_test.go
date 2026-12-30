package codeevidence

import (
	"context"
	"slices"
	"testing"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestRunImpactEvidenceAssessmentPreservesWorkflowTraceScopes(t *testing.T) {
	repository := brokercontracts.RepositoryEvidence{
		Elements:  modelvalue.List[string]{"A", "B"},
		Relations: modelvalue.List[brokercontracts.ImpactRelation]{{Identity: "ab", Origin: "A", Affected: new("B")}},
	}
	complete, err := runImpactEvidenceAssessment(context.Background(), repository, codecontracts.SubmittedChange{Targets: modelvalue.List[string]{"A"}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	innerPartial, err := runImpactEvidenceAssessment(context.Background(), repository, codecontracts.SubmittedChange{Targets: modelvalue.List[string]{"missing"}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	evidenceOnlyPartial, err := runImpactEvidenceAssessment(context.Background(), repository, codecontracts.SubmittedChange{Targets: modelvalue.List[string]{"A"}}, []string{impactEvidenceProposalUnavailableGap}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if complete.terminal.state != impactCompleteReported || innerPartial.terminal.state != impactPartialReported || evidenceOnlyPartial.terminal.state != impactPartialReported ||
		evidenceOnlyPartial.terminal.assessment.trace.Incomplete || len(evidenceOnlyPartial.terminal.assessment.trace.Downstream) != 1 {
		t.Fatalf("workflow/outer terminal states = %q, %q, %q; evidence-only trace = %+v", complete.terminal.state, innerPartial.terminal.state, evidenceOnlyPartial.terminal.state, evidenceOnlyPartial.terminal.assessment.trace)
	}
	assertImpactSteps(t, complete.steps, "returnComplete")
	assertImpactSteps(t, innerPartial.steps, "returnPartial")
	assertImpactSteps(t, evidenceOnlyPartial.steps, "returnComplete")
}

func assertImpactSteps(t *testing.T, steps []modelruntime.Step, terminal string) {
	t.Helper()
	const workflow = "SysengUC12Workflow::AssessCodeChangeImpactWorkflow::"
	const resolve = "SysengUC12Resolution::ResolveImpactInputs::"
	const assess = "SysengUC12Assessment::AssessDependencies::"
	want := []string{workflow + "resolve", resolve + "bindSubmittedEvidence", resolve + "resolveChange", resolve + "establishDirectEffects", workflow + "assess", assess + "traceDependencies", assess + terminal, workflow + "reply"}
	names := make([]string, len(steps))
	for i, step := range steps {
		if step.Kind != "action" {
			t.Fatalf("unexpected step: %+v", step)
		}
		names[i] = step.Name
	}
	if !slices.Equal(want, names) {
		t.Fatalf("unexpected traversal: %+v", names)
	}
}
