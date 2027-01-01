package designcontrol

import (
	"context"
	"crypto/rand"
	"reflect"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (f *StandaloneFinal) advance(next st.Checkpoint) error {
	next.Parent, next.Key = f.Current.Key, rand.Text()
	if err := f.Save(f.Current, next); err != nil {
		return err
	}
	f.Current = next
	return nil
}

func (f *StandaloneFinal) currentObservations() bool {
	return f.Current.Matches(f.Qualification.Scenarios) && (f.Current.PolicyRevision == "" || reflect.DeepEqual(f.Current.Terms, f.Qualification.Scenarios))
}

// A nil prompt permits scheduled work only, never an engineer's decision.
func (f *StandaloneFinal) Review(ctx context.Context) (string, error) {
	q := f.Qualification
	if ctx == nil || ctx.Err() != nil || f.Reviewer.Role != api.CallerRoleEngineer || !identified(f.Reviewer.PrincipalId, f.Reviewer.ProjectId) || f.Check == nil || f.Save == nil {
		return "", errStandalone
	}
	h, a, files, err := f.assembly()
	if err != nil {
		return "", err
	}
	c := f.Current
	digest := designDigest(q)
	scenario, final, err := f.reviewRoutes()
	if err != nil {
		return "", err
	}
	if c.Phase == "complete" {
		if c.Qualification != digest || !f.currentObservations() || !completedStandalone(c, q.Design, q.Revision) {
			return "", errStandalone
		}
		return "complete", nil
	}
	if phase, err := f.prepareSimulation(ctx, files, scenario, digest); err != nil || phase != "" {
		return phase, err
	}
	return f.final(ctx, h, a, files, final)
}
