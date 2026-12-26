package SysengUC01Stage {
    private import ScalarValues::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Capture::UC01CapturedNeeds;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Edit::*;
    private import SysengUC01Checks::*;
    private import SysengDesignTypes::DesignInput;

    item def UC01StageDiscussion {
        doc /* Engineer input that must be resolved before drafting can proceed. */
        attribute unresolved : Boolean default = false;
        attribute interviewRequested : Boolean default = false;
        item material : DesignInput[0..1] default = ();
    }

    item def UC01StageWorkPlan {
        doc /* Recorded authoring, tool and engineer inputs for an ordered attempt. */
        item candidate : UC01Draft;
        item prior : UC01RevisionBinding[0..1] default = ();
        item discussion : UC01StageDiscussion;
        item standaloneRevision : UC01RevisionBinding[0..1] default = () {
            doc /* Project Records observed these exact isolated bytes in the
                   current design session for this stage and predecessor.
                   Design Control supplies this evidence, never the agent.
                   No working model edit or validation is implied. */
        }
        item edit : UC01EditEvidence[0..1] default = ();
        item validation : UC01ValidationAttempt;
        item reply : UC01ApprovalReply[0..1] default = ();
    }

    item def UC01ReviewCall {
        doc /* Workflow-owned context available when reviewing one stage. */
        item plan : UC01StageWorkPlan;
        item current : UC01ReviewLedger;
        attribute order : String[1..*] ordered;
        attribute expectedStage : String;
        item reopened : UC01ApprovedDraft[0..1] default = ();
        attribute correctionRequired : Boolean default = false;
        item capturedNeeds : UC01CapturedNeeds;
    }

    item def UC01StageReview {
        doc /* Outcome with the actual working revision, approval and reported evidence. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item current : UC01ReviewLedger;
        item editEvidence : UC01EditResult[0..1];
        item checkEvidence : UC01CheckResult[0..1];
        item offered : UC01ApprovalOffer[0..1];
        attribute withheld : Boolean;
        attribute affectedStages : String[0..*] ordered;
    }
}

package SysengUC01Preparation {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::*;
    private import SysengUC01Stage::*;
    private import SysengDesignTypes::DesignInput;

    calc def PriorMatches {
        doc /* Keeps a correction or reassessment tied to the actual working draft. */
        in ref priorRevision : UC01RevisionBinding[0..1];
        in ref actualDraft : UC01Draft[0..1];
        return attribute matches : Boolean = if actualDraft->isEmpty() ? priorRevision->isEmpty() else
            (not priorRevision->isEmpty() and SameRevision(priorRevision, actualDraft.revision));
    }

    calc def ContainsSlice {
        doc /* Identifies an observed artifact slice inside a draft. */
        in ref slices : UC01ArtifactSlice[*];
        in attribute key : String;
        return attribute contains : Boolean = slices->exists {
            in slice : UC01ArtifactSlice;
            slice.sliceId == key
        };
    }

    calc def ProtectedSlice {
        doc /* Blocks a write to any approved slice beyond an authorized reopened draft. */
        in ref approvals : UC01ApprovedDraft[*];
        in ref reopened : UC01ApprovedDraft[0..1];
        in attribute key : String;
        return attribute protected : Boolean = approvals->exists {
            in approvalRecord : UC01ApprovedDraft;
            (reopened->isEmpty() or approvalRecord.reviewedOffer.offerId != reopened.reviewedOffer.offerId) and
                ContainsSlice(approvalRecord.reviewedOffer.draft.slices, key)
        };
    }

    calc def SliceBelongsToWork {
        doc /* Binds the observed write scope to this draft or its preceding revision. */
        in ref nextDraft : UC01Draft;
        in ref previousDraft : UC01Draft[0..1];
        in attribute key : String;
        return attribute scoped : Boolean = ContainsSlice(nextDraft.slices, key) or
            (not previousDraft->isEmpty() and ContainsSlice(previousDraft.slices, key));
    }

    calc def SameScope {
        doc /* A revalidation with no write keeps the exact observed artifact scope. */
        in ref oldDraft : UC01Draft;
        in ref newDraft : UC01Draft;
        return attribute matches : Boolean =
            (oldDraft.slices->collect { in slice : UC01ArtifactSlice; slice.sliceId }) ==
            (newDraft.slices->collect { in slice : UC01ArtifactSlice; slice.sliceId }) and
            (oldDraft.slices->collect { in slice : UC01ArtifactSlice; slice.modelPart }) ==
            (newDraft.slices->collect { in slice : UC01ArtifactSlice; slice.modelPart });
    }

    calc def ValidWriteScope {
        doc /* Checks fresh revision identity and the observed slices affected by the proposed write. */
        in ref call : UC01ReviewCall;
        in ref previousDraft : UC01Draft[0..1];
        return attribute valid : Boolean =
            not call.current.committedKeys->includes(call.plan.candidate.revision.revisionKey) and
            not call.plan.edit.touchedSlices->isEmpty() and DistinctText(call.plan.edit.touchedSlices) and
            call.plan.edit.touchedSlices->forAll {
                in touched : String;
                SliceBelongsToWork(call.plan.candidate, previousDraft, touched) and
                    not ProtectedSlice(call.current.approved, call.reopened, touched)
            };
    }

    calc def StageQuestion {
        doc /* Asks about unresolved decisions or requests the missing interview contribution. */
        in ref discussion : UC01StageDiscussion;
        return attribute questionText : String =
            if discussion.unresolved ? "ask a focused question about the unresolved stage decision" else
            if discussion.interviewRequested and not discussion.material->exists {
                in answer : DesignInput;
                HasText(answer.text)
            } ? "the requested engineer interview is missing" else "";
    }

    calc def DraftPreparationBlocker {
        doc /* Identifies the first missing or inconsistent input before an edit or revalidation. */
        in ref call : UC01ReviewCall;
        ref proposed : UC01Draft = call.plan.candidate;
        ref previousDraft : UC01Draft[0..1] = DraftAtStage(call.current.working, call.expectedStage);
        return attribute reason : String =
            if proposed.revision.stageName != call.expectedStage ? "stage plans do not match the selected stage order" else
            if not DraftIsIdentified(proposed) or not DistinctText(proposed.slices->collect {
                in slice : UC01ArtifactSlice;
                slice.sliceId
            }) ? "draft identity or artifact scope is missing" else
            if proposed.slices->exists { in slice : UC01ArtifactSlice;
                ProtectedSlice(call.current.approved, call.reopened, slice.sliceId)
            } ? "the candidate claims a slice of another current approved draft" else
            if not PriorMatches(call.plan.prior, previousDraft) ?
                "the supplied prior revision is not the current working draft" else
            if not InputsAreApproved(proposed, call.current, call.order) ?
                "a complete current approved input read-set is required" else
            if not HasText(call.plan.validation.attemptId) or call.current.attemptIds->includes(call.plan.validation.attemptId) or
                call.plan.validation.sequence <= call.current.lastValidationSequence ?
                "a fresh validation attempt identity is required" else
            if call.plan.standaloneRevision->notEmpty() ?
                (if call.plan.edit->notEmpty() or
                    not SameRevision(call.plan.standaloneRevision, proposed.revision) or
                    call.current.committedKeys->includes(proposed.revision.revisionKey) ?
                    "standalone draft evidence conflicts with the submitted revision" else "") else
            if call.plan.edit->isEmpty() ?
                (if call.correctionRequired or previousDraft->isEmpty() ? "a correction requires an authorised write" else
                    if not SameRevision(proposed.revision, previousDraft.revision) or
                        not SameScope(previousDraft, proposed) ?
                            "revalidation requires the current committed draft and scope" else "") else
            if not ValidWriteScope(call, previousDraft) ?
                "the write revision is reused or the edit touches an unapproved scope" else "";
    }
}
