package modeladapter

import (
	"context"
	"errors"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// DraftInventoryProvider binds the independently resolved export to protected
// artifact and input observations. It must never be supplied by the proposer.
type DraftInventoryProvider func(context.Context, bc.UC01DraftCandidate, []DraftElement) (DraftInventory, error)

type DraftElement struct{ ID, QualifiedName, Kind, Fingerprint string }
type DraftElementInventory struct {
	Fingerprint                     string
	ModelElements, ModelingPatterns []string
	Slices                          []api.UC01ArtifactSlice
}
type DraftInventory struct {
	Candidate  bc.UC01DraftCandidate
	Elements   map[string]DraftElementInventory
	ReadInputs []api.UC01RevisionBinding // nil means unobserved
}

var errIncompleteDraft = errors.New("incomplete or mismatched draft observation")

// InspectDraftEdit requires the gateway's same-version Records read, including
// the independently retained source whenever there is a working predecessor.
func (a Adapter) InspectDraftEdit(ctx context.Context, call bc.ModelEvidenceCall, inventory DraftInventoryProvider) bc.ModelEvidenceResult {
	result := bc.ModelEvidenceResult{Scope: call.Scope}
	if call.Exchange != nil {
		x := *call.Exchange
		result.Exchange = &x
	}
	if !a.matchesDraftRead(call) || inventory == nil {
		result.Blocker = stringPointer(errIncompleteDraft.Error())
		return result
	}
	work, err := a.observeAffected(ctx, call, inventory)
	if err != nil {
		result.Blocker = stringPointer(err.Error())
		return result
	}
	result.AffectedDraft = work
	return result
}

func (a Adapter) matchesDraftRead(call bc.ModelEvidenceCall) bool {
	read := call.DraftReadSet
	if read == nil || read.Schedule == nil || len(read.Schedule.PendingStages) == 0 || call.Exchange == nil || len(call.Draft) == 0 {
		return false
	}
	x := read.Request.Exchange
	stage := read.CurrentStage
	if x.InvocationId == "" || x.InvocationId != call.Exchange.InvocationId || x.RequestId == "" || call.Exchange.RequestId == "" || x == *call.Exchange ||
		stage == "" || stage != read.Request.StageName || stage != read.Schedule.PendingStages[0] || stage == read.Schedule.FinalStage || !slices.Contains(read.Schedule.EffectiveOrder, stage) {
		return false
	}
	expected := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationInspectDraftEdit, Scope: a.Scope, Exchange: call.Exchange, ModelEntry: read.Base.ModelEntry, Draft: call.Draft, DraftReadSet: read, DraftPredecessor: call.DraftPredecessor}
	if !reflect.DeepEqual(call, expected) || a.Scope.ProjectId == "" || a.Scope.SnapshotId == "" || a.Scope != read.Base.Scope {
		return false
	}
	prior := call.DraftPredecessor
	if read.Predecessor == nil {
		return prior == nil
	}
	return prior != nil && prior.Base == read.Base && prior.Revision == *read.Predecessor && prior.Revision.StageName == stage && prior.Revision.RevisionKey != "" && len(prior.Overlay) > 0 && draftFingerprint(modelvalue.List[bc.SourceFile](prior.Overlay)) == prior.Revision.Fingerprint
}

func (a Adapter) observeAffected(ctx context.Context, call bc.ModelEvidenceCall, provider DraftInventoryProvider) (*bc.UC01AffectedDraft, error) {
	before, after, err := a.draftSnapshots(ctx, call)
	if err != nil {
		return nil, err
	}
	next := bc.UC01DraftCandidate{StageName: call.DraftReadSet.CurrentStage, Base: call.DraftReadSet.Base, Fingerprint: draftFingerprint(call.Draft)}
	previous := next
	previous.Fingerprint = ""
	if prior := call.DraftPredecessor; prior != nil {
		previous.Fingerprint = prior.Revision.Fingerprint
	}
	old, err := verifiedInventory(ctx, provider, previous, before)
	if err != nil {
		return nil, err
	}
	// Both exports resolve against today's approved sources. The retained
	// overlay must still read the same stages, now at their current pins.
	currentInput := func(retained, observed api.UC01RevisionBinding) bool {
		return retained.StageName == observed.StageName && slices.Contains(call.DraftReadSet.ApprovedInputs, observed)
	}
	if prior := call.DraftPredecessor; prior != nil && !slices.EqualFunc(prior.ObservedInputs, old.ReadInputs, currentInput) {
		return nil, errIncompleteDraft
	}
	current, err := verifiedInventory(ctx, provider, next, after)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return inventoryDelta(old, current)
}
