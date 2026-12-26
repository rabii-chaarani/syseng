package projectRecords

import (
	"context"
	"reflect"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func designAttempt(t *testing.T, s *PolicyStore) api.AgentAttempt {
	t.Helper()
	return designAttemptForProject(t, s, "proj")
}

func designAttemptForProject(t *testing.T, s *PolicyStore, project string) api.AgentAttempt {
	t.Helper()
	fingerprint := "interview"
	a := api.AgentAttempt{Caller: api.AuthenticatedCaller{PrincipalId: "agent", ProjectId: project, Role: api.CallerRoleAgent}, Operation: "syseng_design", AttemptId: "one", RequestFingerprint: &fingerprint}
	cfg := CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: a.Operation, PolicyRevision: "p1", Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}
	if err := s.InitializeCurrentPolicies(t.Context(), []CurrentAttemptPolicyConfig{cfg}); err != nil {
		t.Fatal(err)
	}
	return a
}

func designCheck() first.Check {
	return first.Policy(func(_ context.Context, p bc.StoredAttemptPolicy) error {
		if !p.StepPermits || p.PolicyRevision != "p1" {
			return errFirstState
		}
		return nil
	})
}

func provisionFirst(t *testing.T, s *PolicyStore, a api.AgentAttempt) (firstState, bc.UC01FirstNeedsCreate) {
	t.Helper()
	return provisionFirstOnBase(t, s, a, draftWork().Candidate.Base)
}

func provisionFirstOnBase(t *testing.T, s *PolicyStore, a api.AgentAttempt, base bc.BoundModelSelection) (firstState, bc.UC01FirstNeedsCreate) {
	t.Helper()
	st := firstState{Base: base, Version: "empty", ProofID: "proof", ProofRevision: "generation", PolicyRevision: "p1"}
	if err := saveRecord(t.Context(), s.db, a.Caller.ProjectId, "", "", "uc01-first-state", "current", st); err != nil {
		t.Fatal(err)
	}
	return st, firstTestCreation(st, a)
}

func firstTestCreation(st firstState, a api.AgentAttempt) bc.UC01FirstNeedsCreate {
	pending := []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases"}
	schedule := bc.UC01DraftStageSchedule{EffectiveOrder: append(pending, "Final validation"), PendingStages: pending, FinalStage: "Final validation"}
	k := bc.UC01FirstNeedsEffectKey{Exchange: bc.EvidenceExchange{InvocationId: "start", RequestId: "create"}, Caller: a.Caller, EffectId: "effect", AdmittedAttemptId: a.AttemptId, InterviewFingerprint: *a.RequestFingerprint, Schedule: schedule, Base: st.Base, ProofId: st.ProofID, ProofRevision: st.ProofRevision, PolicyRevision: st.PolicyRevision, ReservationId: "slot"}
	ad := bc.UC01FirstNeedsWriterAdmission{Key: k, ExpectedFirstStateVersion: st.Version}
	ad.ManagedSession.Exchange = k.Exchange
	return bc.UC01FirstNeedsCreate{Admission: ad}
}

func TestFirstRecovery(t *testing.T) {
	ctx := t.Context()
	s, path, _ := installedRules(t, []installedDraftRule{})
	a := designAttempt(t, s)
	st, c := provisionFirst(t, s, a)
	spent := 0
	reserve := func() first.Reservation { return first.BeforeEntry(func() error { spent++; return nil }) }
	bad := c
	bad.Admission.Key.Schedule.EffectiveOrder = []string{"Needs", "Final validation"}
	bad.Admission.Key.Schedule.PendingStages = []string{"Needs"}
	if _, err := s.CreateFirstNeeds(ctx, a, st, bad, designCheck(), reserve()); err == nil || spent != 0 {
		t.Fatal("incomplete schedule spent reservation")
	}
	if err := s.FirstNeedsReady(ctx, a, st, designCheck()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateFirstNeeds(ctx, a, st, c, designCheck(), reserve()); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenPolicyStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	a = designAttempt(t, reopened)
	query := bc.UC01FirstNeedsRead{Key: c.Admission.Key, Exchange: bc.EvidenceExchange{InvocationId: "restart", RequestId: "recover"}}
	got, err := reopened.ReadFirstNeeds(ctx, a, st, query, designCheck())
	if err != nil || got == nil || got.Current == nil || got.Original == nil || got.Current.DesignVersion != *got.Original.CommittedDesignVersion || !reflect.DeepEqual(got.Current.Schedule, c.Admission.Key.Schedule) {
		t.Fatalf("missing original: %+v %v", got, err)
	}
	if _, err := reopened.CreateFirstNeeds(ctx, a, st, c, designCheck(), reserve()); err == nil || spent != 1 {
		t.Fatal("replayed creation")
	}
}
