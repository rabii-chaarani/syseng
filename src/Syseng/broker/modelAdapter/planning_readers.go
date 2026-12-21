package modeladapter

import (
	"context"
	"errors"
	"reflect"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// PlanningEvidenceProjection is protected launcher evidence for one exact
// project and immutable model revision. It is not a caller or wire input.
type PlanningEvidenceProjection struct {
	Scope              bc.EvidenceScope
	Revision           pc.PlanningRevision
	AbsentRevisionKeys []string
	RuleBindings       []PlanningRuleBinding
}

// PlanningRuleBinding associates one exact Records configuration with the
// model adapter's already-resolved rule result.
type PlanningRuleBinding struct {
	Configured []bc.ConfiguredPlanningRule
	Resolved   []bc.ResolvedPlanningRule
	Blocker    *string
}

type protectedPlanningReaderState struct {
	scope      bc.EvidenceScope
	revision   pc.PlanningRevision
	absent     map[string]struct{}
	ruleByHash map[string]PlanningRuleBinding
}

// PlanningReaders binds typed Planning reads to a protected projection. The
// returned readers retain private copies so launcher or caller mutations
// cannot change evidence already enrolled by the host.
func (a Adapter) PlanningReaders(projection PlanningEvidenceProjection) (planning.RevisionReader, planning.RuleReader, error) {
	state, err := newProtectedPlanningReaderState(a.Scope, projection)
	if err != nil {
		return nil, nil, err
	}
	return state.readRevision, state.readRules, nil
}

func newProtectedPlanningReaderState(scope bc.EvidenceScope, projection PlanningEvidenceProjection) (*protectedPlanningReaderState, error) {
	if scope != projection.Scope || strings.TrimSpace(scope.ProjectId) == "" || strings.TrimSpace(scope.SnapshotId) == "" {
		return nil, errors.New("Planning evidence scope does not match the protected adapter")
	}
	if projection.Revision.RevisionKey != scope.SnapshotId {
		return nil, errors.New("Planning projection is not enrolled for the exact protected revision")
	}
	if err := validatePlanningRevision(projection.Revision); err != nil {
		return nil, err
	}

	state := &protectedPlanningReaderState{
		scope:      scope,
		revision:   clonePlanningRevision(projection.Revision),
		absent:     make(map[string]struct{}, len(projection.AbsentRevisionKeys)),
		ruleByHash: make(map[string]PlanningRuleBinding, len(projection.RuleBindings)),
	}
	for _, key := range projection.AbsentRevisionKeys {
		if strings.TrimSpace(key) == "" || key != strings.TrimSpace(key) || key == scope.SnapshotId {
			return nil, errors.New("Planning absence evidence conflicts with its protected revision")
		}
		if _, exists := state.absent[key]; exists {
			return nil, errors.New("Planning absence evidence contains a duplicate revision")
		}
		state.absent[key] = struct{}{}
	}
	for _, binding := range projection.RuleBindings {
		identity, err := planningConfigurationIdentity(binding.Configured)
		if err != nil {
			return nil, err
		}
		if err := validatePlanningRuleBinding(state.revision, binding); err != nil {
			return nil, err
		}
		if _, exists := state.ruleByHash[identity]; exists {
			return nil, errors.New("Planning projection contains a duplicate rule configuration")
		}
		state.ruleByHash[identity] = clonePlanningRuleBinding(binding)
	}
	return state, nil
}

func validatePlanningRevision(revision pc.PlanningRevision) error {
	tasks := make(map[string]struct{}, len(revision.TasksByIdentity))
	for _, task := range revision.TasksByIdentity {
		if strings.TrimSpace(task.SourceElement) == "" || task.SourceElement != strings.TrimSpace(task.SourceElement) {
			return errors.New("Planning projection contains an incomplete task identity")
		}
		if _, exists := tasks[task.SourceElement]; exists {
			return errors.New("Planning projection contains a duplicate task identity")
		}
		tasks[task.SourceElement] = struct{}{}
	}
	scenarios := make(map[string]struct{}, len(revision.ScenarioNames))
	for _, name := range revision.ScenarioNames {
		if strings.TrimSpace(name) == "" || name != strings.TrimSpace(name) {
			return errors.New("Planning projection contains an incomplete scenario identity")
		}
		if _, exists := scenarios[name]; exists {
			return errors.New("Planning projection contains a duplicate scenario identity")
		}
		if _, exists := tasks[name]; !exists {
			return errors.New("Planning scenario is missing its task projection")
		}
		scenarios[name] = struct{}{}
	}
	for _, link := range revision.DeclaredLinks {
		if err := validatePlanningLink(link, tasks); err != nil {
			return err
		}
	}
	for _, key := range revision.IndeterminateOrderFor {
		if strings.TrimSpace(key) == "" || key != strings.TrimSpace(key) {
			return errors.New("Planning projection contains an incomplete indeterminate-order identity")
		}
		if _, exists := tasks[key]; !exists {
			return errors.New("Planning indeterminate-order evidence has no task projection")
		}
	}
	return nil
}

func validatePlanningRuleBinding(revision pc.PlanningRevision, binding PlanningRuleBinding) error {
	if len(binding.Configured) == 0 {
		return errors.New("Planning rule binding requires a nonempty configuration")
	}
	configured := make(map[string]int, len(binding.Configured))
	for _, rule := range binding.Configured {
		if strings.TrimSpace(rule.Content) == "" {
			return errors.New("Planning rule binding contains empty configured text")
		}
		configured[rule.Content]++
	}
	if binding.Blocker != nil && strings.TrimSpace(*binding.Blocker) == "" {
		return errors.New("Planning rule binding contains an empty blocker")
	}
	tasks := planningTaskIdentities(revision)
	for _, rule := range binding.Resolved {
		if configured[rule.Content] == 0 {
			return errors.New("Planning rule binding resolves text outside its exact configuration")
		}
		configured[rule.Content]--
		for _, link := range rule.PrerequisiteLinks {
			if err := validatePlanningLink(link, tasks); err != nil {
				return err
			}
		}
	}
	if binding.Blocker == nil {
		for _, count := range configured {
			if count != 0 {
				return errors.New("Planning rule binding does not resolve its complete configuration")
			}
		}
	}
	return nil
}

func validatePlanningLink(link bc.PrerequisiteLink, tasks map[string]struct{}) error {
	if strings.TrimSpace(link.Dependent) == "" || strings.TrimSpace(link.Prerequisite) == "" {
		return errors.New("Planning projection contains an incomplete prerequisite link")
	}
	if _, exists := tasks[link.Dependent]; !exists {
		return errors.New("Planning prerequisite dependent has no task projection")
	}
	if _, exists := tasks[link.Prerequisite]; !exists {
		return errors.New("Planning prerequisite target has no task projection")
	}
	return nil
}

func planningTaskIdentities(revision pc.PlanningRevision) map[string]struct{} {
	tasks := make(map[string]struct{}, len(revision.TasksByIdentity))
	for _, task := range revision.TasksByIdentity {
		tasks[task.SourceElement] = struct{}{}
	}
	return tasks
}

func planningConfigurationIdentity(configured []bc.ConfiguredPlanningRule) (string, error) {
	if len(configured) == 0 {
		return "", errors.New("Planning rule binding requires a nonempty configuration")
	}
	return bc.PlanningInputIdentity(configured)
}

func (state *protectedPlanningReaderState) readRevision(ctx context.Context, key bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error) {
	var zero bc.PlanningInputReadReceipt
	if err := validatePlanningRead(ctx, state.scope, key); err != nil {
		return nil, zero, err
	}
	if key.Kind != bc.PlanningInputReadKindRequestedRevision || key.RevisionKey == nil || strings.TrimSpace(*key.RevisionKey) == "" || key.ConfigurationIdentity != nil {
		return nil, zero, errors.New("Planning revision query is incomplete")
	}
	query := clonePlanningReadKey(key)
	if *key.RevisionKey != state.revision.RevisionKey {
		if _, ok := state.absent[*key.RevisionKey]; !ok {
			return nil, zero, errors.New("Planning revision evidence is missing from the protected projection")
		}
		if err := ctx.Err(); err != nil {
			return nil, zero, err
		}
		return nil, bc.PlanningInputReadReceipt{Read: query, Status: bc.PlanningInputReadStatusVerifiedAbsent}, nil
	}
	revision := clonePlanningRevision(state.revision)
	identity, err := bc.PlanningInputIdentity(revision)
	if err != nil {
		return nil, zero, err
	}
	if err := ctx.Err(); err != nil {
		return nil, zero, err
	}
	return &revision, bc.PlanningInputReadReceipt{
		Read: query, Status: bc.PlanningInputReadStatusObserved,
		PayloadIdentity: &identity, EstablishedPin: stringAddress(state.scope.SnapshotId),
	}, nil
}

func (state *protectedPlanningReaderState) readRules(ctx context.Context, key bc.PlanningInputReadKey, configured []bc.ConfiguredPlanningRule) (pc.PlanningRuleResolutionObservation, bc.PlanningInputReadReceipt, error) {
	var zero pc.PlanningRuleResolutionObservation
	var empty bc.PlanningInputReadReceipt
	if err := validatePlanningRead(ctx, state.scope, key); err != nil {
		return zero, empty, err
	}
	if key.Kind != bc.PlanningInputReadKindResolvedRules || key.RevisionKey != nil || key.PinnedRevisionKey == nil || key.ConfigurationIdentity == nil || len(configured) == 0 {
		return zero, empty, errors.New("Planning rule query is incomplete")
	}
	identity, err := planningConfigurationIdentity(configured)
	if err != nil || identity != *key.ConfigurationIdentity {
		return zero, empty, errors.New("Planning rule query does not match the exact configuration identity")
	}
	binding, ok := state.ruleByHash[identity]
	if !ok || !reflect.DeepEqual(binding.Configured, configured) {
		return zero, empty, errors.New("Planning rule resolution is missing from the protected projection")
	}
	observation := pc.PlanningRuleResolutionObservation{
		Status: pc.AcquisitionStatusEstablished, BoundToAdmittedCall: true,
		ConfigurationKey: identity, PinnedKey: state.scope.SnapshotId,
		Rules:   append(pc.PlanningRuleResolutionObservation{}.Rules, cloneResolvedPlanningRules(binding.Resolved)...),
		Blocker: clonePlanningString(binding.Blocker),
	}
	payloadIdentity, err := bc.PlanningInputIdentity(observation)
	if err != nil {
		return zero, empty, err
	}
	if err := ctx.Err(); err != nil {
		return zero, empty, err
	}
	return observation, bc.PlanningInputReadReceipt{
		Read: clonePlanningReadKey(key), Status: bc.PlanningInputReadStatusObserved,
		PayloadIdentity: &payloadIdentity, EstablishedPin: stringAddress(state.scope.SnapshotId), EstablishedConfiguration: &identity,
	}, nil
}

func validatePlanningRead(ctx context.Context, scope bc.EvidenceScope, key bc.PlanningInputReadKey) error {
	if ctx == nil {
		return errors.New("Planning evidence read requires a context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(key.Caller.PrincipalId) == "" || key.Caller.ProjectId != scope.ProjectId || !bc.PlanningCallerRole(key.Caller.Role) ||
		strings.TrimSpace(key.PlanningRequestId) == "" || strings.TrimSpace(key.Exchange.InvocationId) == "" || strings.TrimSpace(key.Exchange.RequestId) == "" {
		return errors.New("Planning evidence read is outside the authenticated host scope")
	}
	if key.PinnedRevisionKey != nil && *key.PinnedRevisionKey != scope.SnapshotId {
		return errors.New("Planning evidence read requested a conflicting immutable pin")
	}
	return nil
}

func clonePlanningReadKey(key bc.PlanningInputReadKey) bc.PlanningInputReadKey {
	key.RevisionKey = clonePlanningString(key.RevisionKey)
	key.PinnedRevisionKey = clonePlanningString(key.PinnedRevisionKey)
	key.ConfigurationIdentity = clonePlanningString(key.ConfigurationIdentity)
	return key
}

func clonePlanningRevision(revision pc.PlanningRevision) pc.PlanningRevision {
	revision.ScenarioNames = append(pc.PlanningRevision{}.ScenarioNames, revision.ScenarioNames...)
	revision.DeclaredLinks = append(pc.PlanningRevision{}.DeclaredLinks, revision.DeclaredLinks...)
	revision.IndeterminateOrderFor = append(pc.PlanningRevision{}.IndeterminateOrderFor, revision.IndeterminateOrderFor...)
	tasks := make(modelvalue.List[bc.ImplementationTask], len(revision.TasksByIdentity))
	for index, task := range revision.TasksByIdentity {
		task.Prerequisites = append([]string(nil), task.Prerequisites...)
		task.Actions = append([]string(nil), task.Actions...)
		task.Components = append([]string(nil), task.Components...)
		task.Interfaces = append([]string(nil), task.Interfaces...)
		task.VerificationCases = append([]string(nil), task.VerificationCases...)
		task.GapNotes = append([]string(nil), task.GapNotes...)
		task.ObservableOutcome = clonePlanningString(task.ObservableOutcome)
		tasks[index] = task
	}
	revision.TasksByIdentity = tasks
	return revision
}

func clonePlanningRuleBinding(binding PlanningRuleBinding) PlanningRuleBinding {
	binding.Configured = append([]bc.ConfiguredPlanningRule(nil), binding.Configured...)
	binding.Resolved = cloneResolvedPlanningRules(binding.Resolved)
	binding.Blocker = clonePlanningString(binding.Blocker)
	return binding
}

func cloneResolvedPlanningRules(rules []bc.ResolvedPlanningRule) []bc.ResolvedPlanningRule {
	cloned := make([]bc.ResolvedPlanningRule, len(rules))
	for index, rule := range rules {
		rule.PrerequisiteLinks = append([]bc.PrerequisiteLink(nil), rule.PrerequisiteLinks...)
		cloned[index] = rule
	}
	return cloned
}

func clonePlanningString(value *string) *string {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func stringAddress(value string) *string {
	cloned := value
	return &cloned
}
