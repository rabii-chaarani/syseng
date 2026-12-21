package gateway

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEarlyEntryNeedsBothLiveAuthorities(t *testing.T) {
	target := bc.UC01EarlyTarget{AttemptId: "request", ScenarioId: "pump"}
	d := bc.WorkflowDispatch{InvocationId: "live", Caller: api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: "plant", PrincipalId: "engineer"}}
	var exact bc.UC01AcceptedEarlyScenario
	exact.Verified.Terms.Request.ScenarioName = target.ScenarioId
	for _, changed := range []string{"owner", "records", "neither"} {
		entered := false
		held := map[string]bool{}
		guard := func(name string) ScenarioAgreementGuard {
			return func(ctx context.Context, c api.AuthenticatedCaller, q bc.UC01EarlyTarget, use func(*bc.UC01ScenarioAgreementRecord) error) error {
				if c != d.Caller || q != target {
					t.Fatal("substituted authority")
				}
				current := exact
				if changed == name {
					current.Verified.Terms.ClosureFingerprint = "other"
				}
				held[name] = true
				defer delete(held, name)
				return use(&bc.UC01ScenarioAgreementRecord{Accepted: &current})
			}
		}
		fence := GuardEarlyLaunch(guard("owner"), guard("records"))
		err := fence(t.Context(), d, target, exact, func(ctx context.Context, r *bc.UC01ScenarioAgreementRecord) error {
			if !held["owner"] || !held["records"] {
				t.Fatal("lost guard")
			}
			entered = true
			return nil
		})
		var denied *EarlySimulationLaunchDenied
		if changed != "neither" && !errors.As(err, &denied) {
			t.Fatal("unverified refusal", err)
		}
		if entered != (changed == "neither") || entered != (err == nil) {
			t.Fatalf("changed %s, entered %v, err %v", changed, entered, err)
		}
	}
}

func TestEarlyCanceledEntryWaitsForRunner(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		accepted, finish, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
		session := newEarlyModelEvidenceSession(ctx, func(ctx context.Context, port bc.ModelEvidencePort) error {
			<-port.Request
			close(accepted)
			<-ctx.Done()
			<-finish
			return ctx.Err()
		})
		defer session.close()
		go func() {
			defer close(returned)
			_, _ = session.exchange(ctx, bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationLaunchEarlySimulation})
		}()
		<-accepted
		cancel()
		synctest.Wait()
		select {
		case <-returned:
			t.Error("guard released before the canceled runner stopped")
		default:
		}
		close(finish)
		<-returned
	})
}
