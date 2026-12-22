package codeevidence

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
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

	examined := *result.Examination
	examined.CitedEvidence = slices.Clone(examined.CitedEvidence)
	examined.Gaps = slices.Clone(examined.Gaps)
	for _, gap := range result.Gaps {
		if gap = strings.TrimSpace(gap); gap != "" {
			examined.Gaps = appendUC14Gap(examined.Gaps, gap)
		}
	}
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

func handleUC14DraftValidation(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.ValidateDrafts) error {
	if strings.TrimSpace(request.ExaminationId) == "" || len(request.Drafts) == 0 {
		return stageUC14DraftValidationBlocker(ctx, port, "Provide an examination ID and at least one exact SysML draft to validate.")
	}
	if port.Staged == nil {
		return errors.New("UC14 workflow reply channel is unavailable")
	}
	if port.RecordSelection == nil || port.ProjectRecords == nil {
		return stageUC14DraftValidationBlocker(ctx, port, "Protected examination records are unavailable. Restore the records service before validating drafts.")
	}
	if dispatch.RepositoryEvidenceScope == nil || dispatch.ModelEvidenceSelection == nil {
		return stageUC14DraftValidationBlocker(ctx, port, "The examination snapshot or validation model entry is not bound to this request. Resolve the same snapshot and model entry before validating drafts.")
	}
	scope := *dispatch.RepositoryEvidenceScope
	boundModel := *dispatch.ModelEvidenceSelection
	if strings.TrimSpace(scope.ProjectId) == "" || strings.TrimSpace(scope.SnapshotId) == "" || scope.ProjectId != dispatch.Caller.ProjectId ||
		boundModel.Scope != scope || strings.TrimSpace(boundModel.ModelEntry) == "" {
		return stageUC14DraftValidationBlocker(ctx, port, "The validation model entry is not bound to the examined project and snapshot. Bind the same project, snapshot, and model entry before validating drafts.")
	}

	selection := &brokercontracts.RecordSelection{Caller: dispatch.Caller, ExaminationId: stringPointer(request.ExaminationId)}
	if err := sendUC14Value(ctx, port.RecordSelection, selection, "protected record selection"); err != nil {
		return err
	}
	var stored *brokercontracts.ProjectRecordsResult
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, open := <-port.ProjectRecords:
		if !open {
			return stageUC14DraftValidationBlocker(ctx, port, "Protected examination records could not be read. Retry after restoring the records service.")
		}
		stored = received
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if stored == nil || stored.Examination == nil {
		blocker := "No protected examination matched the requested ID and caller. Submit a valid examination ID from this project and agent."
		if stored != nil && stored.Blocker != nil && strings.TrimSpace(*stored.Blocker) != "" {
			blocker = strings.TrimSpace(*stored.Blocker)
		}
		return stageUC14DraftValidationBlocker(ctx, port, blocker)
	}
	retained := stored.Examination
	if retained.ExaminationId != request.ExaminationId || retained.Caller != dispatch.Caller {
		return stageUC14DraftValidationBlocker(ctx, port, "The protected examination ID belongs to a different caller or record. Request clarification with the examination owner before validating drafts.")
	}
	if !retained.Examined.Accessible || !retained.Examined.ClearScope || retained.Examined.SnapshotId != scope.SnapshotId ||
		strings.TrimSpace(retained.Examined.Scope) == "" || scope.ProjectId != retained.Caller.ProjectId {
		return stageUC14DraftValidationBlocker(ctx, port, "The protected examination does not establish this accessible snapshot and scope. Request a complete examination for the same project and snapshot before validating drafts.")
	}

	submissions := make(modelvalue.List[codecontracts.Submission], 0, len(request.Drafts))
submissionLoop:
	for index, contents := range request.Drafts {
		if err := ctx.Err(); err != nil {
			return err
		}
		source := modelvalue.List[brokercontracts.SourceFile]{{Path: "model/SubmittedDraft.sysml", Contents: contents}}
		if port.ModelRequest == nil || port.ModelEvidence == nil {
			appendUC14IncompleteDrafts(&submissions, request.Drafts[index:], "Model validation is unavailable. Restore the validation provider and retry these exact drafts.")
			break
		}
		call := &brokercontracts.ModelEvidenceCall{
			Scope: scope, ModelEntry: boundModel.ModelEntry,
			Operation: brokercontracts.ModelEvidenceOperationValidate, Draft: source,
		}
		if err := sendUC14Value(ctx, port.ModelRequest, call, "model validation request"); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			appendUC14IncompleteDrafts(&submissions, request.Drafts[index:], "Model validation request could not be sent: "+err.Error())
			break
		}
		var observed *brokercontracts.ModelEvidenceResult
		select {
		case <-ctx.Done():
			return ctx.Err()
		case received, open := <-port.ModelEvidence:
			if !open {
				appendUC14IncompleteDrafts(&submissions, request.Drafts[index:], "Model validation provider closed before returning a result. Restore the provider and retry these exact drafts.")
				break submissionLoop
			}
			observed = received
		}
		if observed == nil {
			submissions = append(submissions, incompleteUC14Submission(contents, "Model validation provider returned no result.", nil))
			continue
		}
		if observed.Scope != call.Scope {
			return errors.New("UC14 model validation result does not match the bound examination scope")
		}
		if !uc14ExchangeMatches(dispatch.InvocationId, call.Exchange, observed.Exchange) {
			return errors.New("UC14 model validation exchange does not match the gateway assignment")
		}
		fingerprint, err := uc14DraftFingerprint(source)
		if err != nil {
			return fmt.Errorf("fingerprint UC14 submitted draft: %w", err)
		}
		if observed.DraftFingerprint == nil || strings.TrimSpace(*observed.DraftFingerprint) == "" || *observed.DraftFingerprint != fingerprint {
			submissions = append(submissions, incompleteUC14Submission(contents, "Model validation result did not match the exact submitted draft. Retry validation for this draft.", nil))
			continue
		}
		findings := uc14ModelFindings(observed.Diagnostics)
		violationEstablished := uc14HasEstablishedViolation(observed.Diagnostics)
		allChecksSucceeded := !violationEstablished && observed.Blocker == nil
		var blocker *string
		if observed.Blocker != nil {
			value := strings.TrimSpace(*observed.Blocker)
			if value == "" {
				value = "Model validation did not establish completion of all applicable checks."
			}
			blocker = stringPointer(value)
		}
		submissions = append(submissions, codecontracts.Submission{
			Contents: contents, AllChecksSucceeded: allChecksSucceeded,
			ViolationEstablished: violationEstablished, Findings: findings, Blocker: blocker,
		})
	}

	completed, err := runUC14ModellingLifecycle(ctx, retained.Examined, submissions...)
	if err != nil {
		return err
	}
	if len(completed.Presentations) != len(request.Drafts) {
		return fmt.Errorf("UC14 validation produced %d receipts for %d drafts", len(completed.Presentations), len(request.Drafts))
	}
	for index, receipt := range completed.Presentations {
		if receipt.Contents != request.Drafts[index] {
			return fmt.Errorf("UC14 validation receipt %d does not match the exact submitted draft", index)
		}
	}
	reply := contracts.DraftValidationReply{Receipts: completed.Presentations, Clarification: completed.Clarification}
	if err := sendUC14Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "staged result"); err != nil {
		return fmt.Errorf("stage UC14 draft validation reply: %w", err)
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

func stageUC14DraftValidationBlocker(ctx context.Context, port brokercontracts.WorkflowDispatchPort, blocker string) error {
	if port.Staged == nil {
		return errors.New("UC14 workflow reply channel is unavailable")
	}
	if strings.TrimSpace(blocker) == "" {
		blocker = "Validation could not be bound to a protected examination. Request clarification before proceeding."
	}
	reply := contracts.DraftValidationReply{Clarification: modelvalue.List[string]{blocker}}
	if err := sendUC14Value(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Reply: reply}, "staged result"); err != nil {
		return fmt.Errorf("stage UC14 validation clarification: %w", err)
	}
	return nil
}

func appendUC14IncompleteDrafts(submissions *modelvalue.List[codecontracts.Submission], drafts modelvalue.Nonempty[string], blocker string) {
	for _, contents := range drafts {
		*submissions = append(*submissions, incompleteUC14Submission(contents, blocker, nil))
	}
}

func incompleteUC14Submission(contents, blocker string, findings modelvalue.List[string]) codecontracts.Submission {
	return codecontracts.Submission{
		Contents: contents, Findings: slices.Clone(findings), Blocker: stringPointer(blocker),
	}
}

func uc14DraftFingerprint(draft modelvalue.List[brokercontracts.SourceFile]) (string, error) {
	data, err := json.Marshal(draft)
	if err != nil {
		return "", err
	}
	fingerprint := sha256.Sum256(data)
	return hex.EncodeToString(fingerprint[:]), nil
}

func uc14ModelFindings(diagnostics *brokercontracts.ModelDiagnostics) modelvalue.List[string] {
	if diagnostics == nil {
		return nil
	}
	findings := make(modelvalue.List[string], 0, len(diagnostics.Entries))
	for _, diagnostic := range diagnostics.Entries {
		parts := modelvalue.List[string]{}
		if severity := strings.TrimSpace(diagnostic.Severity); severity != "" {
			parts = append(parts, severity)
		}
		if detail := strings.TrimSpace(diagnostic.Text); detail != "" {
			parts = append(parts, detail)
		}
		finding := strings.Join(parts, ": ")
		if diagnostic.SourceLocation != nil && strings.TrimSpace(*diagnostic.SourceLocation) != "" {
			location := strings.TrimSpace(*diagnostic.SourceLocation)
			if finding == "" {
				finding = location
			} else {
				finding += " at " + location
			}
		}
		if finding == "" {
			finding = "Model validation reported a finding without details."
		}
		findings = append(findings, finding)
	}
	return findings
}

func uc14HasEstablishedViolation(diagnostics *brokercontracts.ModelDiagnostics) bool {
	if diagnostics == nil {
		return false
	}
	for _, diagnostic := range diagnostics.Entries {
		severity := strings.ToLower(strings.TrimSpace(diagnostic.Severity))
		if strings.Contains(severity, "error") || strings.Contains(severity, "fatal") || strings.Contains(severity, "violation") {
			return true
		}
	}
	return false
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
	if prefix == "" || !strings.HasPrefix(citation, prefix) {
		return false
	}
	remainder := strings.TrimPrefix(citation, prefix)
	separator := strings.IndexAny(remainder, " \t\r\n")
	if separator <= 0 || strings.TrimSpace(remainder[separator:]) == "" {
		return false
	}
	reference := remainder[:separator]
	colon := strings.LastIndex(reference, ":")
	if colon <= 0 || colon == len(reference)-1 {
		return false
	}
	path, line := reference[:colon], reference[colon+1:]
	if strings.Contains(path, "\\") || strings.Contains(path, ":") || strings.HasPrefix(path, "/") || !uc14LineReference(line) {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func uc14LineReference(line string) bool {
	parts := strings.Split(line, "-")
	if len(parts) == 0 || len(parts) > 2 {
		return false
	}
	first, err := strconv.Atoi(parts[0])
	if err != nil || first <= 0 {
		return false
	}
	if len(parts) == 1 {
		return true
	}
	last, err := strconv.Atoi(parts[1])
	return err == nil && last >= first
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
