package designcontrol

import (
	"context"
	"maps"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (f *StandaloneFinal) checkedPlan(a owner.UC01Assembly, attempt string) owner.UC01FinalValidationPlan {
	seq := int64(len(f.History) + 1)
	plan := owner.UC01FinalValidationPlan{Assembled: a}
	plan.Validation = bc.UC01ValidationAttempt{AttemptId: attempt, Sequence: seq, Checked: a.Revision, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules, bc.UC01CheckKindComponentCycles, bc.UC01CheckKindRequiredApis}, Disposition: bc.UC01ValidationStatePassed, Completed: &bc.DraftValidationEvent{Sequence: seq, DraftFingerprint: a.Revision.Fingerprint, ChecksPassed: true}}
	plan.TraceEvidence = &owner.UC01FinalTraceEvidence{Checked: a.Revision, AttemptId: attempt, Sequence: seq, NeedsTraceable: true, VerificationExpected: true}
	for _, s := range f.Qualification.Scenarios {
		plan.AgreedIds = append(plan.AgreedIds, s.Name+"/"+s.Schedule)
	}
	return plan
}

// Run executes the enrolled batch once. Observe is read-only and can also
// replay the saved observations when an engineer resumes an existing offer.
func (f *StandaloneFinal) finalProviders(c *st.Checkpoint, a owner.UC01Assembly, files []bc.SourceFile) FinalProviders {
	plan := f.checkedPlan(a, c.Attempt)
	observe := func(_ context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		i := slices.Index(plan.AgreedIds, id)
		if i < 0 || r != a.Revision || len(c.Outcomes) != len(plan.AgreedIds) {
			return owner.UC01AgreedScenario{}, errStandalone
		}
		s := f.Qualification.Scenarios[i]
		return owner.UC01AgreedScenario{ScenarioId: id, Request: api.SimulationRequest{ScenarioName: s.Name}, ObservedRevision: r, Disposition: bc.UC01ExecutionStateCompleted, ExpectedBehaviourObserved: maps.Equal(c.Outcomes[i], s.Expected)}, nil
	}
	providers := FinalProviders{Inspect: func(context.Context, []bc.UC01WorkingDraftSource) (owner.UC01FinalValidationPlan, error) {
		return plan, nil
	}, Observe: observe}
	providers.Run = func(ctx context.Context, r api.UC01RevisionBinding, id string) (owner.UC01AgreedScenario, error) {
		if c.Phase != "running" {
			return owner.UC01AgreedScenario{}, errStandalone
		}
		if c.Outcomes == nil {
			var e error
			c.Outcomes, e = f.Check(ctx, files, true)
			if e != nil {
				return owner.UC01AgreedScenario{}, e
			}
		}
		return observe(ctx, r, id)
	}
	return providers
}
