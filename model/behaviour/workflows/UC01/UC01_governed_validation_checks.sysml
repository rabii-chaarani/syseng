package SysengUC01GovernedValidationChecks {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Checks::*;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengUC01GovernedDraftCorrelation::SameDraftExchange;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import SysengWorkflowContracts::SourceFile;
    private import SysengWorkflowDispatchInterface::*;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01GovernedDraftCorrelation::UC01PreparedDraftEffect;
    private import SysengRecordsInterface::ProjectRecordUpdate;

    calc def SameValidationOverlay {
        doc /* Compare ordered normalized paths and contents, retaining repeated values. */
        in ref left : SourceFile[*] ordered;
        in ref right : SourceFile[*] ordered;
        in attribute position : Integer;
        return attribute same : Boolean = if left->size() != right->size() ? false else
            if position > left->size() ? true else
            left#(position).path == right#(position).path and left#(position).contents == right#(position).contents and
            SameValidationOverlay(left, right, position + 1);
    }

    calc def SameValidationSource {
        doc /* Compare the exact project, committed revision, immutable base and observed source. */
        in ref left : UC01WorkingDraftSource;
        in ref right : UC01WorkingDraftSource;
        return attribute same : Boolean = SameRevision(left.revision, right.revision) and
            left.base.scope.projectId == right.base.scope.projectId and left.base.scope.snapshotId == right.base.scope.snapshotId and
            left.base.modelEntry == right.base.modelEntry and
            SameValidationOverlay(left.overlay, right.overlay, 1) and CheckedInputsMatch(left.observedInputs, right.observedInputs, 1);
    }

    calc def SameDraftRegistration {
        doc /* A receipt is bound to the original effect, source and fresh identity. */
        in ref left : UC01DraftValidationRegistration;
        in ref right : UC01DraftValidationRegistration;
        return attribute same : Boolean = SameDraftExchange(left.exchange, right.exchange) and
            HasText(left.effectId) and left.effectId == right.effectId and
            HasText(left.expectedDesignVersion) and left.expectedDesignVersion == right.expectedDesignVersion and
            SameValidationSource(left.source, right.source) and
            HasText(left.validation.attemptId) and left.validation.attemptId == right.validation.attemptId and
            left.validation.sequence == right.validation.sequence;
    }

    calc def RegistrationSettled {
        doc /* Only the exact confirmed registration supplies its new version and authoritative ledger. */
        in ref receipt : UC01DraftValidationRegistrationReceipt;
        return attribute settled : Boolean = receipt.disposition == UC01DraftRegistrationDisposition::registered and
            receipt.registeredDesignVersion->notEmpty() and HasText(receipt.registeredDesignVersion) and
            receipt.registeredDesignVersion != receipt.registration.expectedDesignVersion and
            receipt.registeredLedger->notEmpty() and
            receipt.registeredLedger.attemptIds->includes(receipt.registration.validation.attemptId) and
            receipt.registeredLedger.lastValidationSequence == receipt.registration.validation.sequence;
    }

    calc def IsScopedRegistrationOnly {
        doc /* Pair the registration uniquely with an admitted agent's exact original draft effect. */
        in ref staged : StagedEffect;
        in ref update : ProjectRecordUpdate;
        in ref draftEffect : UC01PreparedDraftEffect;
        return attribute valid : Boolean = staged.kind == EffectKind::updateProject and
            HasText(staged.effectId) and staged.effectId != draftEffect.staged.effectId and
            staged.draftUpdate->isEmpty() and staged.draftValidationRegistration->notEmpty() and
            update.draftValidationRegistration->notEmpty() and staged.effectId == staged.draftValidationRegistration.effectId and
            SameDraftRegistration(staged.draftValidationRegistration, update.draftValidationRegistration) and
            staged.draftValidationRegistration.exchange.invocationId == draftEffect.staged.draftUpdate.preparation.invocationId and
            staged.draftValidationRegistration.exchange.requestId != draftEffect.staged.draftUpdate.preparation.requestId and
            update.caller.projectId == draftEffect.recordUpdate.caller.projectId and
            update.caller.principalId == draftEffect.recordUpdate.caller.principalId and
            update.caller.role == draftEffect.recordUpdate.caller.role and
            update.design->isEmpty() and update.workingDraftSourceCommit->isEmpty() and
            update.draftWrite->isEmpty() and update.draftRuleAuthority->isEmpty() and
            update.planning->isEmpty() and update.planningRules->isEmpty() and update.planningSave->isEmpty() and
            update.planningCheckpoint->isEmpty() and update.planningApplication->isEmpty() and
            update.planningPublication->isEmpty() and update.scenarioUpdates->isEmpty() and update.examination->isEmpty();
    }

    calc def SameWorkingHistory {
        doc /* Preserve the ordered exact working revisions and their independently read scope. */
        in ref prior : UC01Draft[*] ordered;
        in ref registered : UC01Draft[*] ordered;
        in attribute position : Integer;
        return attribute same : Boolean = if prior->size() != registered->size() ? false else
            if position > prior->size() ? true else
            prior#(position).draftId == registered#(position).draftId and
            SameRevision(prior#(position).revision, registered#(position).revision) and
            CheckedInputsMatch(prior#(position).inputs, registered#(position).inputs, 1) and
            SameWorkingHistory(prior, registered, position + 1);
    }

    calc def SameApprovalHistory {
        doc /* Preserve the exact accepted offer and draft revision at every position. */
        in ref prior : UC01ApprovedDraft[*] ordered;
        in ref registered : UC01ApprovedDraft[*] ordered;
        in attribute position : Integer;
        return attribute same : Boolean = if prior->size() != registered->size() ? false else
            if position > prior->size() ? true else
            prior#(position).reviewedOffer.offerId == registered#(position).reviewedOffer.offerId and
            prior#(position).reviewedOffer.draft.draftId == registered#(position).reviewedOffer.draft.draftId and
            SameRevision(prior#(position).reviewedOffer.draft.revision, registered#(position).reviewedOffer.draft.revision) and
            SameApprovalHistory(prior, registered, position + 1);
    }

    calc def RegistrationPreservesHistory {
        doc /* The only authorized ledger change is the one prepared attempt and its new sequence. */
        in ref receipt : UC01DraftValidationRegistrationReceipt;
        in ref previous : UC01ReviewLedger;
        return attribute preserved : Boolean = RegistrationSettled(receipt) and
            receipt.registration.validation.sequence > previous.lastValidationSequence and
            not previous.attemptIds->includes(receipt.registration.validation.attemptId) and
            receipt.registeredLedger.attemptIds == (previous.attemptIds, receipt.registration.validation.attemptId) and
            receipt.registeredLedger.revalidate == previous.revalidate and
            receipt.registeredLedger.committedKeys == previous.committedKeys and
            SameWorkingHistory(previous.working, receipt.registeredLedger.working, 1) and
            SameApprovalHistory(previous.approved, receipt.registeredLedger.approved, 1);
    }

    calc def RegistrationNeedsReadback {
        doc /* Check current authoritative records unless the same registration
               has an exact settled negative. Uncertain replies are reconciled
               only by the original identity, never by repeating registration. */
        in ref original : UC01DraftValidationRegistration;
        in ref settlement : StagedEffectReceipt[0..1];
        return attribute shouldRead : Boolean =
            if settlement->isEmpty() or settlement.effectId != original.effectId or settlement.draftUpdate->notEmpty() ? true
            else if settlement.draftValidationRegistration->isEmpty() ?
                settlement.outcome != "stale pass" and settlement.outcome != "independent denial"
            else if settlement.outcome != "effect produced" or
                not SameDraftRegistration(original, settlement.draftValidationRegistration.registration) or
                settlement.draftValidationRegistration.registeredDesignVersion->notEmpty() or
                settlement.draftValidationRegistration.registeredLedger->notEmpty() ? true
            else settlement.draftValidationRegistration.disposition != UC01DraftRegistrationDisposition::noAttempt and
                settlement.draftValidationRegistration.disposition != UC01DraftRegistrationDisposition::failed;
    }

    calc def RegistrationCurrent {
        doc /* A freshly read settlement must still describe the same exact current registration. */
        in ref requested : UC01DraftRegistrationRead;
        in ref original : UC01DraftValidationRegistration;
        in ref observation : UC01DraftRegistrationObservation;
        return attribute valid : Boolean = SameDraftRegistration(requested.registration, original) and
            requested.exchange.invocationId == original.exchange.invocationId and
            requested.exchange.requestId != original.exchange.requestId and
            SameDraftExchange(requested.exchange, observation.request.exchange) and
            SameDraftRegistration(observation.request.registration, original) and
            observation.receipt->notEmpty() and observation.currentDesignVersion->notEmpty() and
            RegistrationSettled(observation.receipt) and SameDraftRegistration(observation.receipt.registration, original) and
            observation.currentDesignVersion == observation.receipt.registeredDesignVersion;
    }

    calc def ValidationObservationMatches {
        doc /* Keep the actual validation tied to the exact issued exchange and live registered source. */
        in ref requested : UC01RegisteredDraftValidation;
        in ref evidence : UC01RegisteredDraftValidationEvidence;
        return attribute valid : Boolean = SameDraftExchange(requested.exchange, evidence.request.exchange) and
            SameDraftRegistration(requested.registration, evidence.request.registration) and
            requested.registeredDesignVersion == evidence.request.registeredDesignVersion and
            evidence.observed.attemptId == requested.registration.validation.attemptId and
            evidence.observed.sequence == requested.registration.validation.sequence and
            SameRevision(evidence.observed.checked, requested.registration.source.revision) and
            CheckedInputsMatch(requested.registration.source.observedInputs, evidence.observed.checkedInputs, 1);
    }
}
