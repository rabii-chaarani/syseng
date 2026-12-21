package agentHostProfile

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// OutageEvidence records a currently unavailable required tool for one observed
// attempt. Only the trusted host can establish the workflow and policy revision.
type OutageEvidence struct {
	Attempt         contracts.AgentAttempt
	PolicyRevision  string
	Workflow        string
	UnavailableTool string
}

type outageBinding struct {
	caller  contracts.AuthenticatedCaller
	current func(context.Context, contracts.AgentAttempt) (OutageEvidence, error)
}

// WithOutageEvidence returns a wire bound to the deployment's authenticated host
// and independent current prerequisite reader. The reader cannot grant access.
func (wire ObservationWire) WithOutageEvidence(caller contracts.AuthenticatedCaller, current func(context.Context, contracts.AgentAttempt) (OutageEvidence, error)) (ObservationWire, error) {
	if wire.sender.connector == nil || current == nil || caller.Role != contracts.CallerRoleAgent ||
		!validEvidence(caller.PrincipalId) || !validEvidence(caller.ProjectId) {
		return ObservationWire{}, errors.New("outage evidence requires a protected agent, project, and reader")
	}
	wire.outage = &outageBinding{caller: caller, current: current}
	return wire, nil
}

func validEvidence(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != ""
}

func (binding *outageBinding) blocker(ctx context.Context, a contracts.AgentAttempt) string {
	const unresolved = "applicable approved workflow unresolved"
	if binding == nil || a.RequestFingerprint == nil || !validEvidence(*a.RequestFingerprint) {
		return unresolved
	}
	a.Caller = binding.caller
	// The reader must not be able to change the reference fingerprint.
	query := a
	query.RequestFingerprint = new(*a.RequestFingerprint)
	evidence, err := binding.current(ctx, query)
	if err != nil || !evidence.matches(a) {
		return unresolved
	}
	return "unavailable tool: " + evidence.UnavailableTool
}

func (e OutageEvidence) matches(a contracts.AgentAttempt) bool {
	observed := e.Attempt
	return validEvidence(e.PolicyRevision) && validEvidence(e.Workflow) && validEvidence(e.UnavailableTool) &&
		observed.AttemptId == a.AttemptId && observed.Caller == a.Caller && observed.ProfileId == a.ProfileId &&
		observed.Operation == a.Operation && observed.ActualRoute == a.ActualRoute &&
		observed.RequestFingerprint != nil && *observed.RequestFingerprint == *a.RequestFingerprint
}
