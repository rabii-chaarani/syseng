package projectRecords

import (
	"context"
	"database/sql"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RegisteredNeedsPolicy holds the original observation for read-only release.
// Recheck it in the publication transaction, never in a nested store call.
type RegisteredNeedsPolicy struct {
	Writer   DraftWriter
	Attempt  api.AgentAttempt
	Reviewer api.AuthenticatedCaller
	Revision string
	Read     bc.UC01DraftRegistrationObservation
}

func (p RegisteredNeedsPolicy) WithCurrentPolicy(ctx context.Context, a api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
	if !reflect.DeepEqual(a, p.Attempt) || !p.Writer.accepts(a) || use == nil {
		return false, errDraftDenied
	}
	verify := func(tx *sql.Tx) error { return p.checkRegistration(ctx, tx) }
	return p.Writer.Store.withCurrentPolicy(ctx, a, verify, func(fence context.Context, policy bc.StoredAttemptPolicy) error {
		expected := bc.StoredAttemptPolicy{
			ProjectId: a.Caller.ProjectId, AttemptId: a.AttemptId, Operation: a.Operation, PolicyRevision: p.Revision,
			Workflow: "NativeDesign", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true,
		}
		if policy != expected {
			return errDraftDenied
		}
		return use(fence, policy)
	})
}

func (p RegisteredNeedsPolicy) checkRegistration(ctx context.Context, tx *sql.Tx) error {
	observed := bc.UC01DraftRegistrationObservation{Request: p.Read.Request}
	if err := readRegistration(ctx, tx, p.Attempt, &observed); err != nil {
		return err
	}
	if observed.Receipt.Disposition != bc.UC01DraftRegistrationDispositionRegistered || *observed.CurrentDesignVersion != *observed.Receipt.RegisteredDesignVersion || !reflect.DeepEqual(observed, p.Read) {
		return errDraftDenied
	}
	reg := observed.Request.Registration
	if reg.Source.Revision.StageName != "Needs" || len(reg.Source.ObservedInputs) != 0 {
		return errDraftDenied
	}
	work := bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: reg.Source.Base}}
	id, _, err := currentDraftRules(ctx, tx, p.Writer.Path, p.Writer.Anchor, work)
	if err != nil || p.Reviewer != (api.AuthenticatedCaller{ProjectId: id.ProjectId, PrincipalId: id.EngineerPrincipalId, Role: api.CallerRoleEngineer}) {
		return errDraftDenied
	}
	return nil
}
