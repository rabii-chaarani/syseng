package modeladapter

import (
	"context"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// Registered validation stages only the retained overlay. Generic draft
// payloads and mismatched evidence exchanges cannot select other bytes.
func (a Adapter) registeredValidation(ctx context.Context, call bc.ModelEvidenceCall) bc.ModelEvidenceResult {
	q := call.RegisteredDraftValidation
	reg := q.Registration
	src := reg.Source
	id := reg.Validation
	expected := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationValidate, Scope: src.Base.Scope, ModelEntry: src.Base.ModelEntry, Exchange: &q.Exchange, RegisteredDraftValidation: q}
	if !reflect.DeepEqual(call, expected) || q.Exchange.InvocationId == "" || q.Exchange.InvocationId != reg.Exchange.InvocationId || q.Exchange.RequestId == "" || q.Exchange.RequestId == reg.Exchange.RequestId || reg.Exchange.RequestId == "" || reg.EffectId == "" || reg.ExpectedDesignVersion == "" || q.RegisteredDesignVersion == "" || q.RegisteredDesignVersion == reg.ExpectedDesignVersion || id.AttemptId == "" || id.Sequence < 1 || len(src.Overlay) == 0 {
		return blocked(call.Scope, "invalid registered draft validation")
	}
	call.Draft = modelvalue.List[bc.SourceFile](src.Overlay)
	if draftFingerprint(call.Draft) != src.Revision.Fingerprint {
		return blocked(call.Scope, "registered overlay fingerprint changed")
	}
	result := a.validate(ctx, call)
	if result.Blocker != nil {
		return result
	}
	attempt := bc.UC01ValidationAttempt{AttemptId: id.AttemptId, Sequence: id.Sequence, Checked: src.Revision, CheckedInputs: src.ObservedInputs, ChecksRun: []bc.UC01CheckKind{bc.UC01CheckKindModelRules}, Disposition: bc.UC01ValidationStatePassed}
	if result.Diagnostics != nil {
		attempt.Disposition = bc.UC01ValidationStateFailed
	}
	if result.Diagnostics == nil || len(result.Diagnostics.Entries) > 0 && result.Diagnostics.Entries[0].Severity == "architecture" {
		attempt.ChecksRun = append(attempt.ChecksRun, bc.UC01CheckKindComponentCycles, bc.UC01CheckKindRequiredApis)
	}
	attempt.Completed = &bc.DraftValidationEvent{DraftFingerprint: *result.DraftFingerprint, Sequence: id.Sequence, ChecksPassed: result.Diagnostics == nil}
	result.RegisteredDraftValidation = &bc.UC01RegisteredDraftValidationEvidence{Request: *q, Observed: attempt}
	return result
}
