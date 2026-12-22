package codeevidence

import (
	"context"
	"errors"
	"fmt"
	"strings"

	codecontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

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

	submissions, err := validateSubmissions(ctx, port, dispatch, request)
	if err != nil {
		return err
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

func validateSubmissions(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, request contracts.ValidateDrafts) (modelvalue.List[codecontracts.Submission], error) {
	scope := *dispatch.RepositoryEvidenceScope
	boundModel := *dispatch.ModelEvidenceSelection
	submissions := make(modelvalue.List[codecontracts.Submission], 0, len(request.Drafts))
submissionLoop:
	for index, contents := range request.Drafts {
		if err := ctx.Err(); err != nil {
			return nil, err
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
				return nil, ctxErr
			}
			appendUC14IncompleteDrafts(&submissions, request.Drafts[index:], "Model validation request could not be sent: "+err.Error())
			break
		}
		var observed *brokercontracts.ModelEvidenceResult
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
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
			return nil, errors.New("UC14 model validation result does not match the bound examination scope")
		}
		if !uc14ExchangeMatches(dispatch.InvocationId, call.Exchange, observed.Exchange) {
			return nil, errors.New("UC14 model validation exchange does not match the gateway assignment")
		}
		fingerprint, err := uc14DraftFingerprint(source)
		if err != nil {
			return nil, fmt.Errorf("fingerprint UC14 submitted draft: %w", err)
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

	return submissions, nil
}
