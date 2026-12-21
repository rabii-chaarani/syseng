package artifactgeneration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	modelruntime "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// RunComponentStructureOwner handles one gateway dispatch through the typed workflow port.
// exchange must come from trusted broker wiring; the workflow request cannot choose it.
func RunComponentStructureOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort, exchange brokercontracts.EvidenceExchange) error {
	if ctx == nil {
		return errors.New("UC03 owner requires a context")
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC03 workflow dispatch port is incomplete")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var dispatch brokercontracts.WorkflowDispatch
	select {
	case <-ctx.Done():
		return ctx.Err()
	case received, ok := <-port.Dispatch:
		if !ok {
			return errors.New("UC03 workflow dispatch port is closed")
		}
		dispatch = received
	}
	if dispatch.InvocationId == "" {
		return errors.New("UC03 workflow dispatch has no invocation ID")
	}
	request, ok := dispatch.Request.(sysengcontracts.GenerateComponentStructure)
	if !ok {
		if pointer, pointerOK := dispatch.Request.(*sysengcontracts.GenerateComponentStructure); pointerOK && pointer != nil {
			request = *pointer
		} else {
			return fmt.Errorf("UC03 workflow dispatch request is %T", dispatch.Request)
		}
	}

	selectionKey := ""
	if request.Selection != nil {
		selectionKey = *request.Selection
	}
	submittedModel := brokercontracts.SubmittedModel{Readable: false, Components: modelvalue.List[brokercontracts.ComponentEvidence]{}}
	if dispatch.ModelEvidenceSelection != nil {
		bound := *dispatch.ModelEvidenceSelection
		if bound.Scope.ProjectId == "" || bound.Scope.SnapshotId == "" || bound.ModelEntry == "" {
			return errors.New("UC03 gateway dispatch has an incomplete bound model selection")
		}
		if dispatch.Caller.ProjectId != bound.Scope.ProjectId {
			return errors.New("UC03 bound model selection is outside the authenticated project")
		}
		if exchange.InvocationId != dispatch.InvocationId || exchange.RequestId == "" {
			return errors.New("UC03 evidence exchange is not assigned to this invocation")
		}
		if port.ModelRequest == nil || port.ModelEvidence == nil {
			return errors.New("UC03 model evidence port is incomplete")
		}

		requestExchange := exchange
		modelRequest := brokercontracts.ModelEvidenceCall{
			Scope:      bound.Scope,
			Exchange:   &requestExchange,
			ModelEntry: bound.ModelEntry,
			Operation:  brokercontracts.ModelEvidenceOperationInspectStructure,
			Draft:      modelvalue.List[brokercontracts.SourceFile]{},
		}
		if err := sendArtifactValue(ctx, port.ModelRequest, &modelRequest, "UC03 model request"); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result, open := <-port.ModelEvidence:
			if err := ctx.Err(); err != nil {
				return err
			}
			if open && result != nil {
				if result.Scope != bound.Scope {
					return errors.New("UC03 model evidence scope does not match the bound selection")
				}
				if result.Exchange == nil || *result.Exchange != exchange {
					return errors.New("UC03 model evidence exchange does not match the outstanding request")
				}
				if result.Blocker == nil && result.SubmittedModel != nil {
					submittedModel = *result.SubmittedModel
				}
			}
		}
	}

	invocation, err := NewComponentStructureInvocation(nil, modelruntime.Providers{})
	if err != nil {
		return fmt.Errorf("create UC03 lifecycle: %w", err)
	}
	if _, err := invocation.Start(ctx); err != nil {
		return fmt.Errorf("start UC03 lifecycle: %w", err)
	}
	snapshot, err := invocation.SendGenerationRequest(ctx, agcontracts.GenerationRequest{
		SubmittedModel: submittedModel,
		Selection:      structureSelection(selectionKey, submittedModel),
		IntendedUse:    request.IntendedUse,
	})
	if err != nil {
		return fmt.Errorf("run UC03 lifecycle: %w", err)
	}
	reply, err := uc03Reply(snapshot)
	if err != nil {
		return err
	}
	staged := &brokercontracts.StagedWorkflowResult{
		Reply:   reply,
		Effects: modelvalue.List[brokercontracts.StagedEffect]{},
	}
	return sendArtifactValue(ctx, port.Staged, staged, "UC03 staged result")
}

func sendArtifactValue[T any](ctx context.Context, lane chan<- T, value T, name string) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	done := ctx.Done()
	// A gateway peer can close its receive lane during teardown.
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("%s port is closed", name)
		}
	}()
	select {
	case <-done:
		return ctx.Err()
	case lane <- value:
		return nil
	}
}

func uc03Reply(snapshot modelruntime.Snapshot) (sysengcontracts.ComponentStructureReply, error) {
	structure, err := modelvalue.ToGo[*agcontracts.ComponentStructure](snapshot.Slots["structure"], nil)
	if err != nil {
		return sysengcontracts.ComponentStructureReply{}, fmt.Errorf("decode UC03 structure: %w", err)
	}
	failure, err := modelvalue.ToGo[*agcontracts.GenerationFailure](snapshot.Slots["failure"], nil)
	if err != nil {
		return sysengcontracts.ComponentStructureReply{}, fmt.Errorf("decode UC03 failure: %w", err)
	}
	if (structure == nil) == (failure == nil) {
		return sysengcontracts.ComponentStructureReply{}, fmt.Errorf("UC03 lifecycle returned neither or both outcomes in %q", snapshot.State)
	}
	switch snapshot.State {
	case "structureReturned":
		if structure == nil || failure != nil {
			return sysengcontracts.ComponentStructureReply{}, errors.New("UC03 structure state does not match its typed result")
		}
	case "failureReported":
		if failure == nil || structure != nil {
			return sysengcontracts.ComponentStructureReply{}, errors.New("UC03 failure state does not match its typed result")
		}
	default:
		return sysengcontracts.ComponentStructureReply{}, fmt.Errorf("UC03 lifecycle ended in nonterminal state %q", snapshot.State)
	}
	return sysengcontracts.ComponentStructureReply{Structure: structure, Failure: failure}, nil
}

// Resolve a short name only when one component owns it. Leave unmatched
// requests to the modeled workflow so its failure precedence is preserved.
func structureSelection(key string, model brokercontracts.SubmittedModel) string {
	if os.Getenv("SYSENG_ENABLE_ARTIFACT_SETUP") != "1" || key == "" || strings.Contains(key, "::") {
		return key
	}
	match := ""
	for _, c := range model.Components {
		if c.SelectionKey == key {
			return key
		}
		if strings.HasSuffix(c.SelectionKey, "::"+key) {
			if match != "" {
				return key
			}
			match = c.SelectionKey
		}
	}
	if match == "" {
		return key
	}
	return match
}
