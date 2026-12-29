package projectRecords_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestStandaloneRevisionFencePersistenceAndCAS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.sqlite")
	store, attempt, interview, config := openStandaloneFixture(t, path)
	design := "design-one"
	if _, err := store.LoadStandalone(context.Background(), attempt, design); err == nil {
		t.Fatal("ambient standalone read escaped the policy fence")
	}

	revision := projectRecords.StandaloneRevision{
		ID: "revision-one", Stage: "Needs", Fingerprint: "fingerprint-one", Status: "validating",
		Files: []bc.SourceFile{{Path: "model/needs/UC01.sysml", Contents: "package Needs {}"}},
	}
	withStandaloneFence(t, store, attempt, func(ctx context.Context) error {
		rows, err := store.LoadStandalone(ctx, attempt, design)
		if err != nil || len(rows) != 0 {
			t.Fatalf("initial history = (%+v, %v), want empty", rows, err)
		}
		if err := store.SaveStandalone(ctx, attempt, design, interview, "", revision); err != nil {
			return err
		}

		pending := revision
		pending.Status, pending.Offer = "pending", "offer-one"
		if err := store.SaveStandalone(ctx, attempt, design, interview, "stale-head", pending); !errors.Is(err, projectRecords.ErrStandaloneStale) {
			t.Errorf("stale expected head error = %v, want ErrStandaloneStale", err)
		}
		if err := store.SaveStandalone(ctx, attempt, design, interview, revision.ID, pending); err != nil {
			return err
		}

		changedFiles := pending
		changedFiles.Files = []bc.SourceFile{{Path: "model/needs/UC01.sysml", Contents: "mutated"}}
		if err := store.SaveStandalone(ctx, attempt, design, interview, pending.ID, changedFiles); err == nil {
			t.Error("settlement changed immutable files")
		}

		reoffered := pending
		reoffered.Offer = "offer-two"
		if err := store.SaveStandalone(ctx, attempt, design, interview, pending.ID, reoffered); err != nil {
			return err
		}
		stale := reoffered
		stale.Status, stale.Offer, stale.Reviewer = "approved", "offer-one", "reviewer-one"
		if err := store.SaveStandalone(ctx, attempt, design, interview, reoffered.ID, stale); !errors.Is(err, projectRecords.ErrStandaloneStale) {
			t.Errorf("stale offer error = %v, want ErrStandaloneStale", err)
		}

		changedInterview := interview
		changedInterview.Statement.Text = stringPointer("changed interview")
		approved := reoffered
		approved.Status, approved.Reviewer = "approved", "reviewer-one"
		if err := store.SaveStandalone(ctx, attempt, design, changedInterview, reoffered.ID, approved); err == nil {
			t.Error("settlement changed the immutable interview")
		}

		approved.Offer = reoffered.Offer
		if err := store.SaveStandalone(ctx, attempt, design, interview, reoffered.ID, approved); err != nil {
			return err
		}

		next := projectRecords.StandaloneRevision{
			ID: "revision-two", Parent: approved.ID, Stage: "Use cases", Fingerprint: "fingerprint-two", Status: "validating",
			Files:  []bc.SourceFile{{Path: "model/use_cases/UC01.sysml", Contents: "package UseCases {}"}},
			Inputs: []string{approved.ID},
		}
		if err := store.SaveStandalone(ctx, attempt, design, interview, approved.ID, next); err != nil {
			return err
		}
		changedInputs := next
		changedInputs.Status, changedInputs.Offer, changedInputs.Inputs = "pending", "offer-three", nil
		if err := store.SaveStandalone(ctx, attempt, design, interview, next.ID, changedInputs); err == nil {
			t.Error("settlement changed immutable inputs")
		}
		replacement := projectRecords.StandaloneRevision{
			ID: "revision-three", Parent: next.ID, Stage: "Use cases", Fingerprint: "fingerprint-three", Status: "validating",
			Files:  []bc.SourceFile{{Path: "model/use_cases/UC01-retry.sysml", Contents: "package UseCasesRetry {}"}},
			Inputs: []string{approved.ID},
		}
		if err := store.SaveStandalone(ctx, attempt, design, interview, next.ID, replacement); err != nil {
			return err
		}
		delayed := next
		delayed.Status, delayed.Offer = "pending", "late-offer"
		if err := store.SaveStandalone(ctx, attempt, design, interview, next.ID, delayed); !errors.Is(err, projectRecords.ErrStandaloneStale) {
			t.Errorf("delayed obsolete settlement error = %v, want ErrStandaloneStale", err)
		}
		pendingReplacement := replacement
		pendingReplacement.Status, pendingReplacement.Offer = "pending", "offer-three"
		if err := store.SaveStandalone(ctx, attempt, design, interview, replacement.ID, pendingReplacement); err != nil {
			return err
		}
		withheld := pendingReplacement
		withheld.Status, withheld.Reviewer = "withheld", "reviewer-two"
		if err := store.SaveStandalone(ctx, attempt, design, interview, replacement.ID, withheld); err != nil {
			return err
		}

		wrongCaller := attempt
		wrongCaller.Caller.PrincipalId = "agent-two"
		if _, err := store.LoadStandalone(ctx, wrongCaller, design); err == nil {
			t.Error("fence accepted a mismatched caller")
		}
		if _, err := store.LoadStandalone(ctx, attempt, "another-design"); err == nil {
			t.Error("fence accepted a mismatched design scope")
		}
		return nil
	})

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Errorf("close reopened policy store: %v", err)
		}
	})
	if err := reopened.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	withStandaloneFence(t, reopened, attempt, func(ctx context.Context) error {
		rows, err := reopened.LoadStandalone(ctx, attempt, design)
		if err != nil {
			return err
		}
		want := []projectRecords.StandaloneRevision{
			{ID: "revision-one", Stage: "Needs", Fingerprint: "fingerprint-one", Status: "approved", Offer: "offer-two", Reviewer: "reviewer-one",
				Files: []bc.SourceFile{{Path: "model/needs/UC01.sysml", Contents: "package Needs {}"}}},
			{ID: "revision-two", Parent: "revision-one", Stage: "Use cases", Fingerprint: "fingerprint-two", Status: "validating",
				Files: []bc.SourceFile{{Path: "model/use_cases/UC01.sysml", Contents: "package UseCases {}"}}, Inputs: []string{"revision-one"}},
			{ID: "revision-three", Parent: "revision-two", Stage: "Use cases", Fingerprint: "fingerprint-three", Status: "withheld", Offer: "offer-three", Reviewer: "reviewer-two",
				Files: []bc.SourceFile{{Path: "model/use_cases/UC01-retry.sysml", Contents: "package UseCasesRetry {}"}}, Inputs: []string{"revision-one"}},
		}
		if !reflect.DeepEqual(rows, want) {
			t.Fatalf("reopened history = %+v, want chronological history %+v", rows, want)
		}
		return nil
	})

	nonOrdinary := attempt
	nonOrdinary.ProfileId = "syseng-codebasegraph"
	withStandaloneFence(t, reopened, nonOrdinary, func(ctx context.Context) error {
		if err := reopened.SaveStandalone(ctx, nonOrdinary, design, interview, "revision-two", projectRecords.StandaloneRevision{
			ID: "revision-three", Parent: "revision-two", Stage: "Use cases", Fingerprint: "fingerprint-three", Status: "validating",
			Files:  []bc.SourceFile{{Path: "model/use_cases/UC01.sysml", Contents: "package UseCases {}"}},
			Inputs: []string{"revision-one"},
		}); err == nil {
			t.Error("standalone store accepted a non-ordinary profile")
		}
		return nil
	})
}

func TestStandaloneRevisionCanReplaceInterruptedValidation(t *testing.T) {
	store, attempt, interview, _ := openStandaloneFixture(t, filepath.Join(t.TempDir(), "records.sqlite"))
	revision := projectRecords.StandaloneRevision{
		ID: "revision-old", Stage: "Needs", Fingerprint: "fingerprint-old", Status: "validating",
		Files: []bc.SourceFile{{Path: "model/needs/UC01.sysml", Contents: "package Needs {}"}},
	}
	withStandaloneFence(t, store, attempt, func(ctx context.Context) error {
		if err := store.SaveStandalone(ctx, attempt, "design-one", interview, "", revision); err != nil {
			return err
		}
		retry := projectRecords.StandaloneRevision{
			ID: "revision-retry", Parent: revision.ID, Stage: "Needs", Fingerprint: "fingerprint-retry", Status: "validating",
			Files: []bc.SourceFile{{Path: "model/needs/UC01-retry.sysml", Contents: "package NeedsRetry {}"}},
		}
		if err := store.SaveStandalone(ctx, attempt, "design-one", interview, revision.ID, retry); err != nil {
			return err
		}
		delayed := revision
		delayed.Status, delayed.Offer = "pending", "obsolete-offer"
		if err := store.SaveStandalone(ctx, attempt, "design-one", interview, revision.ID, delayed); !errors.Is(err, projectRecords.ErrStandaloneStale) {
			t.Errorf("delayed obsolete settlement error = %v, want ErrStandaloneStale", err)
		}
		return nil
	})
}

func TestStandaloneRequirementsRevisionSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.sqlite")
	store, attempt, interview, config := openStandaloneFixture(t, path)
	design := "requirements-design"

	withStandaloneFence(t, store, attempt, func(ctx context.Context) error {
		stage := func(id, parent, name, fingerprint, file, contents string, inputs []string) error {
			revision := projectRecords.StandaloneRevision{
				ID: id, Parent: parent, Stage: name, Fingerprint: fingerprint, Status: "validating",
				Files: []bc.SourceFile{{Path: file, Contents: contents}}, Inputs: inputs,
			}
			if err := store.SaveStandalone(ctx, attempt, design, interview, parent, revision); err != nil {
				return err
			}
			revision.Status, revision.Offer = "pending", "offer-"+id
			if err := store.SaveStandalone(ctx, attempt, design, interview, id, revision); err != nil {
				return err
			}
			revision.Status, revision.Reviewer = "approved", "reviewer-"+id
			return store.SaveStandalone(ctx, attempt, design, interview, id, revision)
		}
		if err := stage("needs", "", "Needs", "fingerprint-needs", "Needs.sysml", "package Needs {}", nil); err != nil {
			return err
		}
		if err := stage("use-cases", "needs", "Use cases", "fingerprint-use-cases", "UseCases.sysml", "package UseCases {}", []string{"needs"}); err != nil {
			return err
		}
		if err := stage("requirements", "use-cases", "Requirements and verification planning", "fingerprint-requirements",
			"Requirements.sysml", "package Requirements {}", []string{"needs", "use-cases"}); err != nil {
			return err
		}
		r := projectRecords.StandaloneRevision{ID: "design", Parent: "requirements", Stage: "Behaviour, architecture and interfaces", Status: "validating", Fingerprint: "fp", Files: []bc.SourceFile{{Path: "Design.sysml", Contents: "package Design {}"}}, Inputs: []string{"needs", "use-cases", "requirements"}}
		save := func(expected string, next projectRecords.StandaloneRevision) error {
			return store.SaveStandalone(ctx, attempt, design, interview, expected, next)
		}
		stale := func(expected string, next projectRecords.StandaloneRevision) {
			t.Helper()
			if err := save(expected, next); !errors.Is(err, projectRecords.ErrStandaloneStale) {
				t.Fatalf("expected stale %s, got %v", expected, err)
			}
		}
		if err := save(r.Parent, r); err != nil {
			return err
		}
		retry := r
		retry.Parent, retry.ID = r.ID, "recheck"
		if err := save("validate:"+r.ID, retry); err != nil {
			return err
		}
		r.Status, r.Offer = "pending", "old"
		stale(r.ID, r)
		fresh := retry
		fresh.ID, fresh.Parent = "fresh", retry.ID
		retry.Status, retry.Offer = "pending", "current"
		if err := save(retry.ID, retry); err != nil {
			return err
		}
		stale("validate:"+retry.ID, fresh)
		stale(retry.ID, fresh)
		rotation := retry
		rotation.Offer = "other"
		stale(retry.ID, rotation)
		if err := save("review:"+retry.ID, fresh); err != nil {
			return err
		}
		retry.Status, retry.Reviewer = "approved", "engineer"
		stale(retry.ID, retry)
		retry.Status = "withheld"
		stale(retry.ID, retry)
		late := fresh
		late.ID, late.Parent = "late", fresh.ID
		fresh.Status, fresh.Offer = "pending", "latest"
		if err := save(fresh.ID, fresh); err != nil {
			return err
		}
		fresh.Status, fresh.Reviewer = "withheld", "engineer"
		if err := save(fresh.ID, fresh); err != nil {
			return err
		}
		stale("review:"+fresh.ID, late)
		return nil
	})

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Errorf("close reopened policy store: %v", err)
		}
	})
	if err := reopened.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}

	withStandaloneFence(t, reopened, attempt, func(ctx context.Context) error {
		rows, err := reopened.LoadStandalone(ctx, attempt, design)
		if err != nil {
			return err
		}
		if len(rows) != 6 || rows[5].Status != "withheld" {
			t.Fatalf("reopened history has %d revisions, want 6 ending in withheld", len(rows))
		}
		requirements := rows[2]
		if requirements.ID != "requirements" || requirements.Parent != "use-cases" ||
			requirements.Stage != "Requirements and verification planning" || requirements.Status != "approved" ||
			requirements.Fingerprint != "fingerprint-requirements" || requirements.Reviewer != "reviewer-requirements" ||
			len(requirements.Inputs) != 2 || requirements.Inputs[0] != "needs" || requirements.Inputs[1] != "use-cases" ||
			len(requirements.Files) != 1 || requirements.Files[0] != (bc.SourceFile{Path: "Requirements.sysml", Contents: "package Requirements {}"}) {
			t.Fatalf("reopened requirements revision = %+v", requirements)
		}
		return nil
	})
}

func TestStandaloneRevisionPolicyRollback(t *testing.T) {
	store, attempt, interview, _ := openStandaloneFixture(t, filepath.Join(t.TempDir(), "records.sqlite"))
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close policy store: %v", err)
		}
	})
	rollback := errors.New("rollback current policy transaction")
	revision := projectRecords.StandaloneRevision{ID: "revision-rollback", Stage: "Needs", Fingerprint: "fingerprint-rollback", Status: "validating", Files: []bc.SourceFile{{Path: "model/needs/UC01.sysml", Contents: "package Needs {}"}}}
	found, err := store.WithCurrentPolicy(context.Background(), attempt, func(ctx context.Context, _ bc.StoredAttemptPolicy) error {
		if err := store.SaveStandalone(ctx, attempt, "design-one", interview, "", revision); err != nil {
			return err
		}
		return rollback
	})
	if !found || !errors.Is(err, rollback) {
		t.Fatalf("policy fence result = (found %t, err %v), want rollback", found, err)
	}

	withStandaloneFence(t, store, attempt, func(ctx context.Context) error {
		rows, err := store.LoadStandalone(ctx, attempt, "design-one")
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Fatalf("rolled-back history = %+v, want empty", rows)
		}
		return nil
	})
}

func openStandaloneFixture(t *testing.T, path string) (*projectRecords.PolicyStore, api.AgentAttempt, api.UC01CapturedNeeds, projectRecords.CurrentAttemptPolicyConfig) {
	t.Helper()
	caller := api.AuthenticatedCaller{PrincipalId: "agent-one", ProjectId: "project-one", Role: api.CallerRoleAgent}
	attempt := api.AgentAttempt{Caller: caller, ProfileId: "installed-codex", AttemptId: "attempt-one", Operation: "syseng_design"}
	config := projectRecords.CurrentAttemptPolicyConfig{
		Caller: caller, Operation: attempt.Operation, PolicyRevision: "policy-one",
		Workflow: "StandaloneDesign", Step: "review", RequiredTool: attempt.Operation, RequiredStep: "review", StepPermits: true,
	}
	store, err := projectRecords.OpenPolicyStore(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close policy store: %v", err)
		}
	})
	if err := store.ReplaceCurrentPolicies(context.Background(), []projectRecords.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	statement := "capture needs"
	return store, attempt, api.UC01CapturedNeeds{Statement: api.DesignInput{Text: &statement}}, config
}

func withStandaloneFence(t *testing.T, store *projectRecords.PolicyStore, attempt api.AgentAttempt, use func(context.Context) error) {
	t.Helper()
	found, err := store.WithCurrentPolicy(context.Background(), attempt, func(ctx context.Context, _ bc.StoredAttemptPolicy) error {
		return use(ctx)
	})
	if err != nil || !found {
		t.Fatalf("WithCurrentPolicy = (found %t, err %v)", found, err)
	}
}

func stringPointer(v string) *string { return &v }
