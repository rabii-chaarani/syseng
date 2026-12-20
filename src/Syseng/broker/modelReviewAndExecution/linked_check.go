package modelreviewandexecution

import (
	"context"
	"errors"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// AssessCheck applies the registered case criteria to a completed observation.
type AssessCheck func(string, bc.EndedExecution) (review.VerificationVerdict, string)

// RunLinkedCheck stages one response. The gateway supplies a resolved target or
// a resolution failure and owns the only connection to the execution provider.
func RunLinkedCheck(ctx context.Context, port bc.WorkflowDispatchPort, resolution review.ResolutionEvidence, assess AssessCheck) error {
	var dispatch bc.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case dispatch = <-port.Dispatch:
	}
	call, ok := dispatch.Request.(api.VerifyLinkedBehaviour)
	if !ok || dispatch.Caller.Role != api.CallerRoleEngineer || dispatch.Attempt != nil || dispatch.InvocationId == "" ||
		call.CaseId != resolution.CaseId || call.Behaviour != resolution.Behaviour {
		return errors.New("unmatched verification dispatch")
	}
	runner, err := requestCheckEvidence(ctx, port, resolution.Target, assess)
	if err != nil {
		return err
	}
	result, _, err := RunVerifyLinkedBehaviourWorkflow(ctx, VerifyLinkedBehaviourWorkflowInput{
		SelectedBehaviour: call.Behaviour, SelectedCase: call.CaseId, Resolutions: []review.ResolutionEvidence{resolution}, Runner: runner,
	}, nil)
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port.Staged <- &bc.StagedWorkflowResult{Reply: api.LinkedVerificationReply(result.Reply)}:
		return nil
	}
}

func assessObservation(target bc.VerificationTarget, observation bc.RunnerObservation, assess AssessCheck) review.RunnerEvidence {
	e := review.RunnerEvidence{LaunchObservations: observation.LaunchObservations, LaunchCause: observation.LaunchCause, Ended: observation.Ended}
	if e.LaunchCause != nil || e.Ended == nil {
		return incompleteLaunch(e)
	}
	e.Determination = review.VerificationVerdictInconclusive
	e.Reason = new("insufficient execution evidence")
	if e.Ended.ActualBuild == nil || *e.Ended.ActualBuild != target.BuildId || strings.TrimSpace(e.Ended.Termination) == "" || assess == nil {
		return e
	}
	sample := *e.Ended
	sample.ActualBuild = new(*sample.ActualBuild)
	sample.Observations = slices.Clone(sample.Observations)
	verdict, reason := assess(target.Criteria, sample)
	switch verdict {
	case review.VerificationVerdictPassed, review.VerificationVerdictFailed:
		e.Determination = verdict
		e.Reason = nil
	case review.VerificationVerdictInconclusive:
		if strings.TrimSpace(reason) != "" {
			e.Reason = &reason
		}
	}
	return e
}

func requestCheckEvidence(ctx context.Context, port bc.WorkflowDispatchPort, selected *bc.VerificationTarget, assess AssessCheck) (review.RunnerEvidence, error) {
	var empty review.RunnerEvidence
	if selected == nil {
		return empty, nil
	}
	target := *selected
	target.Functions = slices.Clone(target.Functions)
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case port.CheckTarget <- &target:
	}
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case result := <-port.RunnerEvidence:
		if result == nil {
			return empty, errors.New("missing check observation")
		}
		return assessObservation(*selected, *result, assess), nil
	}
}

func incompleteLaunch(e review.RunnerEvidence) review.RunnerEvidence {
	if e.Ended != nil {
		e.LaunchObservations = append(e.LaunchObservations, e.Ended.Observations...)
		e.Ended = nil
		e.LaunchCause = new("conflicting launch and termination evidence")
	} else if e.LaunchCause == nil || strings.TrimSpace(*e.LaunchCause) == "" {
		e.LaunchCause = new("no execution evidence")
	}
	return e
}
