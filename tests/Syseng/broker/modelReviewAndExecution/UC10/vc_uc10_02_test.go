// Code generated from a modeled verification fixture. DO NOT EDIT.
package verification_test

import (
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	component "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type uc10Scenario struct {
	name                 string
	suffix               int
	termination, verdict string
	missing, launch      string
	attribution          string
	matches              int
}

func uc10Optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func uc10Invocation(sample uc10Scenario) contracts.VerificationInvocation {
	id := strconv.Itoa(sample.suffix)
	behaviour := "behaviour" + id
	target := broker.VerificationTarget{
		CaseId: "case" + id, ModelRevision: "revision" + id, Criteria: "criteria" + id, CheckId: "check" + id,
		Functions: []string{"primary" + id, "helper" + id}, BuildId: "build" + id,
	}
	decoy := broker.VerificationTarget{
		CaseId: "other-case", ModelRevision: "other-revision", Criteria: "other-criteria", CheckId: "other-check",
		Functions: []string{"other-function"}, BuildId: "other-build",
	}
	resolutions := []contracts.ResolutionEvidence{
		{Behaviour: behaviour, CaseId: "other-case", Target: &decoy, Observations: []string{"other observations"}},
		{Behaviour: "other-behaviour", CaseId: target.CaseId, Target: &decoy, Observations: []string{"other behaviour observations"}},
	}
	selected := &target
	if sample.missing != "" {
		selected = nil
	}
	for range sample.matches {
		resolutions = append(resolutions, contracts.ResolutionEvidence{
			Behaviour: behaviour, CaseId: target.CaseId, Target: selected, Cause: uc10Optional(sample.missing),
			Observations: []string{"resolve " + id},
		})
	}
	actualBuild := target.BuildId
	switch sample.attribution {
	case "absent":
		actualBuild = ""
	case "other":
		actualBuild = "decoy-build"
	}
	termination := sample.termination
	if termination == "" {
		termination = "normal"
	}
	verdict := sample.verdict
	if verdict == "" {
		verdict = "passed"
	}
	var reason *string
	if verdict == "inconclusive" {
		reason = uc10Optional("insufficient " + termination + " evidence " + id)
	}
	return contracts.VerificationInvocation{
		Behaviour: behaviour, CaseId: target.CaseId, Resolutions: resolutions,
		Runner: contracts.RunnerEvidence{
			LaunchCause: uc10Optional(sample.launch), LaunchObservations: []string{"launch " + id},
			Ended: &broker.EndedExecution{
				ActualBuild: uc10Optional(actualBuild), Termination: termination,
				Observations: []string{"behaviour " + id, "output " + id},
			},
			Determination: contracts.VerificationVerdict(verdict), Reason: reason,
		},
	}
}

func uc10CheckReply(t *testing.T, sample uc10Scenario, wanted contracts.VerificationReply) {
	t.Helper()
	payload, err := modelvalue.FromGo(uc10Invocation(sample))
	if err != nil {
		t.Fatal(err)
	}
	instance, err := component.NewLinkedVerificationAttempt(modelvalue.Slots{"invocation": payload}, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := instance.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reply, err := modelvalue.ToGo[contracts.VerificationReply](snapshot.Slots["reply"], nil)
	if err != nil || !reflect.DeepEqual(reply, wanted) {
		t.Fatalf("reply %+v, want %+v, error %v", reply, wanted, err)
	}
	if snapshot.State != string(wanted.Verdict) {
		t.Fatalf("terminal state %q, want %q", snapshot.State, wanted.Verdict)
	}
	started := slices.ContainsFunc(snapshot.Trace, func(step modelruntime.Step) bool {
		return step.Kind == "action" && strings.HasSuffix(step.Name, "::startCheck")
	})
	if wantStarted := sample.matches == 1 && sample.missing == "" && sample.launch == ""; started != wantStarted {
		t.Fatalf("linked check started %t, want %t, trace %+v", started, wantStarted, snapshot.Trace)
	}
	retained := instance.Snapshot()
	if retained.State != snapshot.State || !reflect.DeepEqual(retained.Slots["reply"], snapshot.Slots["reply"]) {
		t.Fatalf("retained snapshot changed: %+v", retained)
	}
}

func TestVCUC1002(t *testing.T) {
	for _, sample := range []uc10Scenario{
		{name: "success", suffix: 5, verdict: "passed", matches: 1},
		{name: "failed", suffix: 6, verdict: "failed", matches: 1},
		{name: "earlyConclusive", suffix: 7, termination: "early", verdict: "passed", matches: 1},
	} {
		t.Run(sample.name, func(t *testing.T) {
			t.Parallel()
			id := strconv.Itoa(sample.suffix)
			uc10CheckReply(t, sample, contracts.VerificationReply{
				Verdict:       contracts.VerificationVerdict(sample.verdict),
				Observations:  []string{"behaviour " + id, "output " + id},
				ModelRevision: uc10Optional("revision" + id), TestedBuild: uc10Optional("build" + id),
			})
		})
	}
}
