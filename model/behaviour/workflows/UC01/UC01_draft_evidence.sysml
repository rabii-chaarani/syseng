package SysengUC01Drafts {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Capture::UC01CapturedNeeds;
    private import SysengDesignTypes::DesignInput;
    private import ControlFunctions::*;

    enum def UC01Outcome {
        doc /* Observable disposition of workflow work. */
        enum accepted;
        enum rejected;
        enum blocked;
        enum retry;
        enum question;
        enum complete;
        enum failed;
        enum unavailable;
        enum timedOut;
        enum notRequested;
    }

    enum def UC01Actor {
        doc /* Origin of an engineer or agent response. */
        enum engineer;
        enum agent;
    }

    enum def UC01ModelPart {
        doc /* The five deliverables required by UC01. */
        enum needsAndUseCases;
        enum requirements;
        enum architectureAndInterfaces;
        enum behaviour;
        enum verificationCases;
    }

    item def UC01ArtifactSlice {
        doc /* Identifies individual model elements in one deliverable. */
        attribute sliceId : String;
        attribute modelPart : UC01ModelPart;
    }

    item def UC01RevisionBinding {
        doc /* Binds a stage to one exact draft revision and fingerprint. */
        attribute stageName : String;
        attribute revisionKey : String;
        attribute fingerprint : String;
    }

    item def UC01Draft {
        doc /* Observed authored content, coverage, and complete input revisions. */
        attribute draftId : String default = "";
        item revision : UC01RevisionBinding;
        item slices : UC01ArtifactSlice[1..*] ordered;
        item inputs : UC01RevisionBinding[0..*] ordered;
        attribute inputsObserved : Boolean default = false;
        item needsBasis : UC01CapturedNeeds[0..1] default = ();
        item authoringMaterial : DesignInput[0..1] default = ();
    }

    item def UC01ApprovalOffer {
        doc /* The checked draft and attempt identity shown for engineer review. */
        attribute offerId : String default = "";
        item draft : UC01Draft;
    }

    item def UC01ApprovedDraft {
        doc /* Immutable snapshot of the actual offer accepted by an engineer. */
        item reviewedOffer : UC01ApprovalOffer;
    }

    enum def UC01Decision {
        doc /* Explicit choices available to a reviewer. */
        enum approve;
        enum withhold;
    }

    item def UC01ApprovalReply {
        doc /* An actor's explicit decision about one emitted offer. */
        attribute responder : UC01Actor;
        attribute choice : UC01Decision;
        attribute offerId : String default = "";
        attribute draftId : String default = "";
    }

    calc def SameRevision {
        doc /* Compares stage identity, revision key and exact content. */
        in ref left : UC01RevisionBinding;
        in ref right : UC01RevisionBinding;
        return attribute matches : Boolean = left.stageName == right.stageName and
            left.revisionKey == right.revisionKey and left.fingerprint == right.fingerprint;
    }

    calc def HasText {
        doc /* Requires a supplied nonempty identity or reported detail. */
        in attribute supplied : String[0..1];
        return attribute present : Boolean = not supplied->isEmpty() and supplied != "";
    }

    calc def DraftIsIdentified {
        doc /* Checks that a draft has actual identity and scope. */
        in ref candidate : UC01Draft;
        return attribute identified : Boolean =
            HasText(candidate.draftId) and HasText(candidate.revision.stageName) and
            HasText(candidate.revision.revisionKey) and HasText(candidate.revision.fingerprint) and
            not candidate.slices->isEmpty() and candidate.slices->forAll {
                in slice : UC01ArtifactSlice;
                HasText(slice.sliceId)
            };
    }
}

package SysengUC01Ledger {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;

    item def UC01ReviewLedger {
        doc /* Current committed drafts and active approvals from the ordered run. */
        item working : UC01Draft[0..*] ordered;
        item approved : UC01ApprovedDraft[0..*] ordered;
        attribute revalidate : String[0..*] ordered;
        attribute committedKeys : String[0..*] ordered;
        attribute attemptIds : String[0..*] ordered;
        attribute lastValidationSequence : Integer;
    }

    calc def DraftAtStage {
        doc /* Finds the committed draft at a stage in local workflow evidence. */
        in ref drafts : UC01Draft[*] ordered;
        in attribute name : String;
        return ref matched : UC01Draft[0..1] = drafts->select {
            in seen : UC01Draft;
            seen.revision.stageName == name
        };
    }

    calc def ApprovedOffer {
        doc /* Resolves a previously accepted offer in the active review ledger. */
        in ref approvals : UC01ApprovedDraft[*] ordered;
        in attribute offerKey : String;
        return ref matched : UC01ApprovedDraft[0..1] = approvals->select {
            in observed : UC01ApprovedDraft;
            observed.reviewedOffer.offerId == offerKey
        };
    }

    calc def EarlierStage {
        doc /* A draft may read approved outputs of stages before its own. */
        in attribute order : String[*] ordered;
        in attribute sourceStage : String;
        in attribute consumingStage : String;
        in attribute position : Integer;
        return attribute earlier : Boolean = if position > order->size() or
            order#(position) == consumingStage ? false else
            (order#(position) == sourceStage or EarlierStage(order, sourceStage, consumingStage, position + 1));
    }

    calc def ApprovalMatches {
        doc /* Looks up a current approval for the exact observed input revision. */
        in ref approvals : UC01ApprovedDraft[*];
        in ref inputRevision : UC01RevisionBinding;
        return attribute found : Boolean = approvals->exists {
            in approvedDraft : UC01ApprovedDraft;
            SameRevision(approvedDraft.reviewedOffer.draft.revision, inputRevision)
        };
    }

    calc def TextOccursOnce {
        doc /* Detects duplicated identity in an ordered set of observations. */
        in attribute keys : String[*] ordered nonunique;
        in attribute identity : String;
        return attribute uniqueMatch : Boolean = keys->select { in key : String; key == identity }->size() == 1;
    }

    calc def DistinctText {
        doc /* Rejects missing and repeated observation keys. */
        in attribute keys : String[*] ordered nonunique;
        return attribute distinct : Boolean = keys->forAll {
            in key : String;
            key != "" and TextOccursOnce(keys, key)
        };
    }

    calc def InputsAreApproved {
        doc /* Validates the complete draft read-set against actual prior approvals. */
        in ref proposed : UC01Draft;
        in ref ledger : UC01ReviewLedger;
        in attribute order : String[*] ordered;
        return attribute valid : Boolean = proposed.inputsObserved and
            (order#(1) == proposed.revision.stageName or not proposed.inputs->isEmpty()) and
            DistinctText(proposed.inputs->collect { in read : UC01RevisionBinding; read.stageName }) and
            proposed.inputs->forAll {
                in read : UC01RevisionBinding;
                EarlierStage(order, read.stageName, proposed.revision.stageName, 1) and
                ApprovalMatches(ledger.approved, read)
            };
    }
}

package SysengUC01Reassessment {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::*;

    calc def ReadsRevision {
        doc /* Checks a recorded direct edge in the draft's complete read-set. */
        in ref consumer : UC01Draft;
        in attribute revisionKey : String;
        return attribute reads : Boolean = consumer.inputs->exists {
            in inputRevision : UC01RevisionBinding;
            inputRevision.revisionKey == revisionKey
        };
    }

    calc def FollowsRevision {
        doc /* Follows recorded exact-revision reads to a superseded prerequisite. */
        in ref consumer : UC01Draft;
        in attribute supersededKey : String;
        in ref drafts : UC01Draft[*];
        in attribute visited : String[*] ordered;
        return attribute dependsOn : Boolean = ReadsRevision(consumer, supersededKey) or drafts->exists {
            in intermediate : UC01Draft;
            not visited->includes(intermediate.revision.revisionKey) and
                ReadsRevision(consumer, intermediate.revision.revisionKey) and
                FollowsRevision(intermediate, supersededKey, drafts, (visited, intermediate.revision.revisionKey))
        };
    }

    calc def ImpactAtStage {
        doc /* Identifies pending and already approved drafts affected by a change. */
        in ref drafts : UC01Draft[*] ordered;
        in attribute supersededKey : String;
        in attribute stage : String;
        return attribute affected : Boolean = drafts->exists {
            in consumer : UC01Draft;
            consumer.revision.stageName == stage and
                FollowsRevision(consumer, supersededKey, drafts, (consumer.revision.revisionKey))
        };
    }

    action def ReassessDependentDrafts {
        doc /* Records an actual commit and revokes affected approvals before validation. */
        in item previousLedger : UC01ReviewLedger;
        in item committedDraft : UC01Draft;
        in item reopened : UC01ApprovedDraft[0..1] default = ();
        in attribute selectedOrder : String[*] ordered;
        out item updatedLedger : UC01ReviewLedger;
        out attribute affectedStages : String[0..*] ordered = ();

        first start;
        then action invalidateAffectedApprovals {
            assign affectedStages := if reopened->isEmpty() ? () else selectedOrder->select {
                in stage : String;
                stage != committedDraft.revision.stageName and
                    ImpactAtStage(previousLedger.working, reopened.reviewedOffer.draft.revision.revisionKey, stage)
            };
            assign updatedLedger := new UC01ReviewLedger(
                working = (previousLedger.working->select {
                    in draft : UC01Draft;
                    draft.revision.stageName != committedDraft.revision.stageName
                }, committedDraft),
                approved = previousLedger.approved->select {
                    in approvalRecord : UC01ApprovedDraft;
                    approvalRecord.reviewedOffer.draft.revision.stageName != committedDraft.revision.stageName and
                    not affectedStages->includes(approvalRecord.reviewedOffer.draft.revision.stageName)
                },
                revalidate = selectedOrder->select {
                    in stage : String;
                    stage != committedDraft.revision.stageName and
                        (previousLedger.revalidate->includes(stage) or affectedStages->includes(stage))
                },
                committedKeys = (previousLedger.committedKeys, committedDraft.revision.revisionKey),
                attemptIds = previousLedger.attemptIds, lastValidationSequence = previousLedger.lastValidationSequence);
        }
        then done;
    }
}
