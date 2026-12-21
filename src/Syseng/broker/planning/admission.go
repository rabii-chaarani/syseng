package planning

import (
	"context"
	"errors"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type RevisionReader func(context.Context, bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error)
type RuleReader func(context.Context, bc.PlanningInputReadKey, []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error)

type InputReaders struct {
	Revision      RevisionReader
	Configuration func(context.Context, bc.PlanningInputReadKey) (*bc.ProjectRecordsResult, error)
	Resolution    RuleReader
}

// AcceptedInput keeps independent live evidence. A legacy durable record alone
// cannot establish the immutable revision needed for a correction.
type AcceptedInput struct {
	Identity     string
	Pin          string
	RevisionHash string
	Pending      pc.CallRoute
}

func (a AcceptedInput) key(proof bc.PlanningAdmissionProof, kind bc.PlanningInputReadKind) bc.PlanningInputReadKey {
	k := bc.PlanningInputReadKey{Caller: proof.Caller, PlanningRequestId: proof.RequestIdentity, Exchange: bc.EvidenceExchange{InvocationId: proof.Exchange.InvocationId, RequestId: string(kind)}, Kind: kind}
	if a.Pin != "" {
		k.PinnedRevisionKey = &a.Pin
	}
	return k
}

func (a *AcceptedInput) readRevision(ctx context.Context, proof bc.PlanningAdmissionProof, name string, read RevisionReader) (*pc.PlanningRevision, error) {
	if read == nil {
		return nil, errors.New("revision provider missing")
	}
	key := a.key(proof, bc.PlanningInputReadKindRequestedRevision)
	key.RevisionKey = &name
	query := key
	requested := name
	query.RevisionKey = &requested
	revision, receipt, err := read(ctx, query)
	if err != nil {
		return nil, err
	}
	if !cleanInput(receipt, key) || receipt.EstablishedConfiguration != nil {
		return nil, errors.New("mismatched revision read")
	}
	if revision == nil && receipt.Status == bc.PlanningInputReadStatusVerifiedAbsent && samePlanningPin(receipt.EstablishedPin, key.PinnedRevisionKey) && receipt.PayloadIdentity == nil {
		return nil, nil
	}
	hash, err := bc.PlanningInputIdentity(revision)
	if err != nil || revision == nil || revision.RevisionKey != name || receipt.Status != bc.PlanningInputReadStatusObserved || receipt.PayloadIdentity == nil || *receipt.PayloadIdentity != hash || receipt.EstablishedPin == nil || *receipt.EstablishedPin == "" {
		return nil, errors.New("revision evidence unavailable")
	}
	if a.Pin != "" && (a.Pin != *receipt.EstablishedPin || a.RevisionHash != "" && a.RevisionHash != hash) {
		return nil, errors.New("revision changed after acceptance")
	}
	a.RevisionHash = hash
	a.Pin = *receipt.EstablishedPin
	return revision, nil
}

func (a AcceptedInput) readRules(ctx context.Context, proof bc.PlanningAdmissionProof, read InputReaders, attempt *pc.PlanningAttempt) error {
	key := a.key(proof, bc.PlanningInputReadKindConfiguredRules)
	if read.Configuration == nil {
		return errors.New("configuration reader missing")
	}
	result, err := read.Configuration(ctx, key)
	if err != nil {
		return err
	}
	if result == nil || result.Blocker != nil {
		return errors.New("configuration absent")
	}
	hash, err := bc.PlanningInputIdentity(result.ConfiguredRules)
	receipt := result.PlanningRead
	if err != nil || receipt == nil || !cleanInput(*receipt, key) || receipt.Status != bc.PlanningInputReadStatusObserved || !samePlanningPin(receipt.EstablishedPin, &a.Pin) || !samePlanningPin(receipt.PayloadIdentity, &hash) || !samePlanningPin(receipt.EstablishedConfiguration, &hash) {
		return errors.New("configuration evidence unavailable")
	}
	attempt.ConfiguredRules = result.ConfiguredRules
	if len(result.ConfiguredRules) == 0 {
		return nil
	}
	if read.Resolution == nil {
		return errors.New("rule provider missing")
	}
	key = a.key(proof, bc.PlanningInputReadKindResolvedRules)
	key.ConfigurationIdentity = &hash
	query := a.key(proof, bc.PlanningInputReadKindResolvedRules)
	configuration := hash
	query.ConfigurationIdentity = &configuration
	rules := slices.Clone(result.ConfiguredRules)
	resolution, ack, err := read.Resolution(ctx, query, rules)
	if err != nil {
		return err
	}
	identity, err := bc.PlanningInputIdentity(resolution)
	if err != nil || !cleanInput(ack, key) || !slices.Equal(rules, result.ConfiguredRules) || ack.Status != bc.PlanningInputReadStatusObserved || !samePlanningPin(ack.PayloadIdentity, &identity) || !samePlanningPin(ack.EstablishedPin, &a.Pin) || !samePlanningPin(ack.EstablishedConfiguration, &hash) || resolution.Status != pc.AcquisitionStatusEstablished || !resolution.BoundToAdmittedCall || resolution.PinnedKey != a.Pin || resolution.ConfigurationKey != hash {
		return errors.New("rule resolution unavailable")
	}
	attempt.RuleBlocker = resolution.Blocker
	attempt.ResolvedRules = resolution.Rules
	return nil
}

func (a *AcceptedInput) Evaluate(ctx context.Context, proof bc.PlanningAdmissionProof, request api.WorkflowCall, record *bc.RequestEvidence, read InputReaders) (pc.PlanningCallResult, error) {
	var zero pc.PlanningCallResult
	caller := proof.Caller.PrincipalId
	attempt := pc.PlanningAttempt{AllocatedId: proof.RequestIdentity, Pending: pc.CallRouteFresh, Record: record}
	var revision string
	var call pc.PlanningCall
	switch r := request.(type) {
	case api.StartPlanning:
		revision = r.ModelRevision
		call = pc.StartPlanning{CallerId: caller, ModelRevision: revision, ScenarioSelections: r.ScenarioSelections}
	case api.ContinuePlanning:
		if record == nil || a.Identity == "" || a.Identity != proof.OwnerIdentity || a.Pin == "" {
			return zero, errors.New("original planning owner unavailable")
		}
		revision = record.ModelRevision
		attempt.Pending = a.Pending
		call = pc.ContinuePlanning{CallerId: caller, RequestId: r.RequestId, Corrections: r.Corrections}
	default:
		return zero, errors.New("unsupported planning call")
	}
	rev, err := a.readRevision(ctx, proof, revision, read.Revision)
	if err != nil {
		return zero, err
	}
	if rev == nil && record != nil {
		// Unavailability at the original pin closes the accepted request
		// before any submitted corrections or rules can take effect.
		closed := *record
		closed.Closed = true
		return pc.PlanningCallResult{Recipient: caller, RequestId: record.RequestId, Record: &closed, Outcome: "unavailableRevision", Details: []string{revision}, Pending: a.Pending}, nil
	}
	if rev != nil {
		attempt.Revisions = []pc.PlanningRevision{*rev}
	}
	input := GenerateImplementationPlanWorkflowInput{PlanningInput: call, CallerId: caller, ObservationSet: attempt}
	output, _, err := RunGenerateImplementationPlanWorkflow(ctx, input, noSaveProviders())
	if err != nil || output.Result.Outcome != "configureRules" {
		return output.Result, err
	}
	if err := a.readRules(ctx, proof, read, &input.ObservationSet); err != nil {
		return zero, err
	}
	if len(input.ObservationSet.ConfiguredRules) == 0 {
		return output.Result, nil
	}
	if input.ObservationSet.RuleBlocker == nil {
		return a.inspect(ctx, proof, input)
	}
	output, _, err = RunGenerateImplementationPlanWorkflow(ctx, input, noSaveProviders())
	return output.Result, err
}

func cleanInput(receipt bc.PlanningInputReadReceipt, key bc.PlanningInputReadKey) bool {
	return reflect.DeepEqual(receipt.Read, key) && receipt.AcceptedStateIdentity == nil && receipt.AcceptedPhase == ""
}
