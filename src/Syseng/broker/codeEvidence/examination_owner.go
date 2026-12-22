package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// RunExaminationOwner handles one UC14 examination through the governed
// repository and project-record ports.
func RunExaminationOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	if ctx == nil {
		return errors.New("UC14 owner requires a context")
	}
	if port.Dispatch == nil {
		return errors.New("UC14 workflow dispatch port is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var dispatch brokercontracts.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, open := <-port.Dispatch:
		if !open {
			return errors.New("UC14 workflow dispatch port is closed")
		}
		dispatch = received
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return handleUC14Examination(ctx, port, dispatch)
}

func handleUC14Examination(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch) error {
	if strings.TrimSpace(dispatch.InvocationId) == "" || dispatch.Caller.Role != contracts.CallerRoleAgent ||
		strings.TrimSpace(dispatch.Caller.PrincipalId) == "" || strings.TrimSpace(dispatch.Caller.ProjectId) == "" {
		return errors.New("UC14 examination requires an authenticated agent caller")
	}
	switch request := dispatch.Request.(type) {
	case contracts.ValidateDrafts:
		return handleUC14DraftValidation(ctx, port, dispatch, request)
	case *contracts.ValidateDrafts:
		if request == nil {
			return errors.New("UC14 draft validation request is nil")
		}
		return handleUC14DraftValidation(ctx, port, dispatch, *request)
	case contracts.ExamineCodebase:
		return handleUC14CodebaseExamination(ctx, port, dispatch, request)
	case *contracts.ExamineCodebase:
		if request == nil {
			return errors.New("UC14 examination request is nil")
		}
		return handleUC14CodebaseExamination(ctx, port, dispatch, *request)
	default:
		return fmt.Errorf("UC14 workflow dispatch request is %T", dispatch.Request)
	}
}

func handleUC14CodebaseExamination(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.ExamineCodebase) error {
	if strings.TrimSpace(request.Repository.SnapshotKey) == "" {
		return errors.New("UC14 requires a requested repository snapshot")
	}
	if dispatch.RepositoryEvidenceScope == nil ||
		strings.TrimSpace(dispatch.RepositoryEvidenceScope.ProjectId) == "" ||
		strings.TrimSpace(dispatch.RepositoryEvidenceScope.SnapshotId) == "" ||
		dispatch.RepositoryEvidenceScope.ProjectId != dispatch.Caller.ProjectId {
		return errors.New("UC14 repository scope is not bound to the authenticated project")
	}
	if port.Staged == nil {
		return errors.New("UC14 workflow reply channel is unavailable")
	}
	if port.RepositoryRequest == nil || port.RepositoryEvidence == nil {
		return errors.New("UC14 repository evidence port is unavailable")
	}

	scope := *dispatch.RepositoryEvidenceScope
	call := &brokercontracts.RepositoryEvidenceCall{Scope: scope, UseCaseId: "UC14"}
	if request.Scope != nil && strings.TrimSpace(*request.Scope) != "" {
		call.Selection = modelvalue.List[string]{strings.TrimSpace(*request.Scope)}
	}
	if err := sendUC14Value(ctx, port.RepositoryRequest, call, "repository request"); err != nil {
		return err
	}
	var result *brokercontracts.RepositoryEvidenceResult
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, open := <-port.RepositoryEvidence:
		if !open {
			return errors.New("UC14 repository evidence channel is closed")
		}
		result = received
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if result == nil {
		return stageUC14Blocker(ctx, port, scope, request.Scope, "Repository evidence was unavailable. Restore access to the requested snapshot and retry the examination.")
	}
	if !uc14ExchangeMatches(dispatch.InvocationId, call.Exchange, result.Exchange) {
		return errors.New("UC14 repository evidence exchange does not match the gateway assignment")
	}
	if result.Scope != scope {
		return stageUC14Blocker(ctx, port, scope, request.Scope, "Repository evidence did not match the admitted snapshot. Resolve the requested snapshot and retry the examination.")
	}
	if result.Examination == nil {
		blocker := "Repository evidence did not establish the requested snapshot and scope. Provide readable source and test evidence for the requested scope."
		if len(result.Gaps) > 0 {
			blocker = strings.Join(result.Gaps, "; ")
		}
		return stageUC14Blocker(ctx, port, scope, request.Scope, blocker)
	}

	examined, requestedScope := qualifyExamination(result, scope, request)
	run, err := runUC14ModellingLifecycle(ctx, examined)
	if err != nil {
		return err
	}
	reply := contracts.ExaminationReply{
		SnapshotId:    stringPointer(scope.SnapshotId),
		Scope:         uc14ReplyScope(request.Scope, examined.Scope),
		Gaps:          slices.Clone(examined.Gaps),
		Clarification: slices.Clone(run.Clarification),
	}
	if run.Evidence != nil {
		if !run.Evidence.Accessible || !run.Evidence.ClearScope || run.Evidence.SnapshotId != scope.SnapshotId ||
			(requestedScope != "" && strings.TrimSpace(run.Evidence.Scope) != requestedScope) {
			return errors.New("UC14 lifecycle returned evidence outside the admitted snapshot or scope")
		}
		reply.ExaminationId = stringPointer(dispatch.InvocationId)
		reply.SnapshotId = stringPointer(run.Evidence.SnapshotId)
		reply.Scope = stringPointer(run.Evidence.Scope)
		reply.CitedEvidence = slices.Clone(run.Evidence.CitedEvidence)
		reply.Gaps = slices.Clone(run.Evidence.Gaps)
		if err := retainUC14Examination(ctx, port, dispatch, *run.Evidence); err != nil {
			return err
		}
	} else if len(reply.Clarification) == 0 {
		reply.Clarification = modelvalue.List[string]{"The requested snapshot or modelling scope could not be established. Provide access to the requested snapshot and identify the intended code elements."}
	}
	if err := sendUC14Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "staged result"); err != nil {
		return fmt.Errorf("stage UC14 examination reply: %w", err)
	}
	return nil
}

func runUC14ModellingLifecycle(ctx context.Context, examined brokercontracts.Examination, submissions ...codecontracts.Submission) (codecontracts.CompletedRun, error) {
	invocation, err := NewCodebaseModellingInvocation(modelvalue.Slots{}, nil)
	if err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("create UC14 lifecycle: %w", err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("start UC14 lifecycle: %w", err)
	}
	snapshot, err := invocation.SendModellingInvocation(ctx, codecontracts.ModellingInvocation{
		Examination: examined, Submissions: modelvalue.List[codecontracts.Submission](submissions),
	})
	if err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("run UC14 modelling workflow: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return codecontracts.CompletedRun{}, err
	}
	raw := snapshot.Slots["result"]
	if raw == nil {
		return codecontracts.CompletedRun{}, errors.New("UC14 lifecycle returned no result")
	}
	completed, err := modelvalue.ToGo[codecontracts.CompletedRun](raw, nil)
	if err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("read UC14 lifecycle result: %w", err)
	}
	return completed, nil
}

func uc14ExchangeMatches(invocationID string, request, response *brokercontracts.EvidenceExchange) bool {
	return request != nil && response != nil && request.InvocationId == invocationID &&
		strings.TrimSpace(request.RequestId) != "" && *request == *response
}

func appendUC14Gap(gaps modelvalue.List[string], gap string) modelvalue.List[string] {
	if !slices.Contains(gaps, gap) {
		return append(gaps, gap)
	}
	return gaps
}

func stringPointer(value string) *string { return &value }

func sendUC14Value[T any](ctx context.Context, lane chan<- T, value T, name string) (err error) {
	if lane == nil {
		return fmt.Errorf("UC14 %s lane is unavailable", name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = fmt.Errorf("UC14 %s lane is closed", name)
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case lane <- value:
		return nil
	}
}
