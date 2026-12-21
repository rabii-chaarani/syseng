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
	request, ok := dispatch.Request.(contracts.ExamineCodebase)
	if !ok {
		if pointer, pointerOK := dispatch.Request.(*contracts.ExamineCodebase); pointerOK && pointer != nil {
			request = *pointer
		} else {
			return fmt.Errorf("UC14 workflow dispatch request is %T", dispatch.Request)
		}
	}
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

	examined := *result.Examination
	examined.CitedEvidence = slices.Clone(examined.CitedEvidence)
	examined.Gaps = slices.Clone(examined.Gaps)
	if examined.SnapshotId != scope.SnapshotId {
		examined.Accessible = false
		examined.CitedEvidence = nil
		examined.SnapshotId = scope.SnapshotId
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not resolve to the requested snapshot; provide evidence from that snapshot.")
	}
	requestedScope := ""
	if request.Scope != nil {
		requestedScope = strings.TrimSpace(*request.Scope)
	}
	if requestedScope != "" && strings.TrimSpace(examined.Scope) != requestedScope {
		examined.ClearScope = false
		examined.CitedEvidence = nil
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not resolve to the requested scope; identify the intended code elements.")
	}
	if strings.TrimSpace(examined.Scope) == "" {
		examined.ClearScope = false
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence did not identify a clear modelling scope; identify the intended code elements.")
	}
	if examined.Accessible && (result.GraphGeneration == nil || strings.TrimSpace(*result.GraphGeneration) == "") {
		examined.Accessible = false
		examined.CitedEvidence = nil
		examined.Gaps = appendUC14Gap(examined.Gaps, "Repository evidence generation was unavailable; provide a readable snapshot and fresh source and test evidence.")
	}
	if examined.Accessible && examined.ClearScope {
		examined.CitedEvidence = qualifyUC14Citations(examined, examined.CitedEvidence, &examined.Gaps)
	}

	run, err := runUC14ModellingLifecycle(ctx, examined)
	if err != nil {
		return err
	}
	reply := contracts.ExaminationReply{
		SnapshotId:    stringPointer(scope.SnapshotId),
		Scope:         uc14ReplyScope(request.Scope, examined.Scope),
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

func runUC14ModellingLifecycle(ctx context.Context, examined brokercontracts.Examination) (codecontracts.CompletedRun, error) {
	invocation, err := NewCodebaseModellingInvocation(modelvalue.Slots{}, nil)
	if err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("create UC14 lifecycle: %w", err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		return codecontracts.CompletedRun{}, fmt.Errorf("start UC14 lifecycle: %w", err)
	}
	snapshot, err := invocation.SendModellingInvocation(ctx, codecontracts.ModellingInvocation{Examination: examined})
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

func retainUC14Examination(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, examined brokercontracts.Examination) error {
	if port.RecordUpdate == nil || port.CommitReceipt == nil {
		return errors.New("UC14 protected examination record port is unavailable")
	}
	record := &brokercontracts.RetainedExamination{
		ExaminationId: dispatch.InvocationId,
		Caller:        dispatch.Caller,
		Examined:      examined,
	}
	update := &brokercontracts.ProjectRecordUpdate{Caller: dispatch.Caller, Examination: record}
	if err := sendUC14Value(ctx, port.RecordUpdate, update, "protected record update"); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case receipt, open := <-port.CommitReceipt:
		if !open {
			return errors.New("UC14 protected record commit receipt channel is closed")
		}
		if receipt == nil || !receipt.Committed {
			return errors.New("UC14 examination record was not committed")
		}
	}
	return nil
}

func stageUC14Blocker(ctx context.Context, port brokercontracts.WorkflowDispatchPort, scope brokercontracts.EvidenceScope, requestedScope *string, blocker string) error {
	if strings.TrimSpace(blocker) == "" {
		blocker = "Repository evidence was unavailable. Provide access to the requested snapshot and scope."
	}
	reply := contracts.ExaminationReply{
		SnapshotId:    stringPointer(scope.SnapshotId),
		Scope:         uc14ReplyScope(requestedScope, ""),
		Gaps:          modelvalue.List[string]{blocker},
		Clarification: modelvalue.List[string]{blocker},
	}
	if err := sendUC14Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "staged result"); err != nil {
		return fmt.Errorf("stage UC14 blocked examination reply: %w", err)
	}
	return nil
}

func qualifyUC14Citations(examined brokercontracts.Examination, citations modelvalue.List[string], gaps *modelvalue.List[string]) modelvalue.List[string] {
	prefix := strings.TrimSpace(examined.SnapshotId) + ":" + strings.TrimSpace(examined.Scope) + "/"
	qualified := make(modelvalue.List[string], 0, len(citations))
	for _, citation := range citations {
		if uc14CitationMatches(citation, prefix) {
			qualified = append(qualified, citation)
			continue
		}
		*gaps = appendUC14Gap(*gaps, "An evidence item lacked a source reference for the requested snapshot and scope; provide a qualified source citation.")
	}
	return qualified
}

func uc14CitationMatches(citation, prefix string) bool {
	citation = strings.TrimSpace(citation)
	if !strings.HasPrefix(citation, prefix) {
		return false
	}
	reference := strings.TrimSpace(strings.TrimPrefix(citation, prefix))
	if end := strings.IndexAny(reference, " \t"); end >= 0 {
		reference = reference[:end]
	}
	return reference != "" && strings.Contains(reference, ":")
}

func uc14ReplyScope(requested *string, observed string) *string {
	if requested != nil && strings.TrimSpace(*requested) != "" {
		return stringPointer(strings.TrimSpace(*requested))
	}
	if strings.TrimSpace(observed) == "" {
		return nil
	}
	return stringPointer(strings.TrimSpace(observed))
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
