package designcontrol

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// A recovered presentation must reuse its observations. Only a saved
// agreement for these terms can authorize a new execution.
func (f *StandaloneFinal) prepareSimulation(ctx context.Context, files []bc.SourceFile, scenario api.DecisionRoute, digest string) (string, error) {
	c := f.Current
	if _, err := f.Check(ctx, files, false); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if c.Qualification != digest || c.Phase != "presented" && c.Phase != "agreed" {
		phase, err := f.agree(ctx, files, scenario, digest)
		if err != nil || phase != "agreed" {
			return phase, err
		}
	}
	return "", f.startSimulation()
}

func (f *StandaloneFinal) agree(ctx context.Context, files []bc.SourceFile, scenario api.DecisionRoute, digest string) (string, error) {
	q := f.Qualification
	next := st.Checkpoint{Assembly: q.Fingerprint, Qualification: digest, Reviewer: f.Reviewer, Phase: "agreed"}
	if f.Settings.PolicyRevision != "" {
		next.ScenarioOrigin, next.PolicyRevision, next.Terms = scenario, f.Settings.PolicyRevision, q.Scenarios
		next.ScenarioPolicyRevision = next.PolicyRevision
	}
	if scenario == api.DecisionRouteHumanReview {
		choice, err := f.scenarioChoice(ctx, files)
		if err != nil {
			return "", err
		}
		switch choice {
		case "":
			return "outstanding", nil
		case "withheld":
			next.Phase = "declined"
		case "approved":
		default:
			return "", errStandalone
		}
	}
	if err := f.advance(next); err != nil {
		return "", err
	}
	return next.Phase, nil
}

func (f *StandaloneFinal) scenarioChoice(ctx context.Context, files []bc.SourceFile) (string, error) {
	if f.Prompt == nil {
		return "", nil
	}
	q := f.Qualification
	terms, err := json.MarshalIndent(q.Scenarios, "", "  ")
	if err != nil {
		return "", err
	}
	choice, err := f.Prompt(ctx, f.Reviewer.ProjectId, "Standalone scenario agreement", q.Revision, q.Fingerprint, append([]bc.SourceFile{{Path: "Scenario selection and independent expectations", Contents: string(terms)}}, files...))
	if err != nil || ctx.Err() != nil {
		return "", errStandalone
	}
	return choice, nil
}

func (f *StandaloneFinal) startSimulation() error {
	next := f.Current
	if f.Settings.PolicyRevision != "" && !reflect.DeepEqual(next.Terms, f.Qualification.Scenarios) {
		return errStandalone
	}
	if next.Phase != "agreed" {
		return nil
	}
	next.Phase, next.Attempt = "running", rand.Text()
	next.PolicyRevision = f.Settings.PolicyRevision
	if next.PolicyRevision != "" {
		next.AgreementKey = f.Current.Key
	}
	return f.advance(next)
}
