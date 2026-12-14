package SysengUC01Assembly {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::*;

    item def UC01AssemblySlice {
        doc /* Observed slice in the assembled candidate and its approved source revision. */
        item slice : UC01ArtifactSlice;
        item sourceRevision : UC01RevisionBinding;
    }

    item def UC01Assembly {
        doc /* A complete candidate identity and the observed coverage of its five model parts. */
        attribute candidateId : String;
        item revision : UC01RevisionBinding;
        item manifest : UC01AssemblySlice[0..*] ordered;
    }

    calc def AssemblyContains {
        doc /* Requires the same scope and fingerprint in the observed candidate. */
        in ref manifest : UC01AssemblySlice[*];
        in ref revision : UC01RevisionBinding;
        in ref slice : UC01ArtifactSlice;
        return attribute present : Boolean = manifest->exists {
            in assembled : UC01AssemblySlice;
            assembled.slice.sliceId == slice.sliceId and assembled.slice.modelPart == slice.modelPart and
                SameRevision(assembled.sourceRevision, revision)
        };
    }

    calc def DraftIsAssembled {
        doc /* Checks every slice covered by an actually approved draft. */
        in ref manifest : UC01AssemblySlice[*];
        in ref draft : UC01Draft;
        return attribute present : Boolean = draft.slices->forAll {
            in slice : UC01ArtifactSlice;
            AssemblyContains(manifest, draft.revision, slice)
        };
    }

    calc def SliceIsApproved {
        doc /* An assembled slice must come from a current positively approved draft. */
        in ref approvals : UC01ApprovedDraft[*];
        in ref assembled : UC01AssemblySlice;
        return attribute approved : Boolean = approvals->exists {
            in approvedDraft : UC01ApprovedDraft;
            SameRevision(approvedDraft.reviewedOffer.draft.revision, assembled.sourceRevision) and
                approvedDraft.reviewedOffer.draft.slices->exists {
                    in approvedSlice : UC01ArtifactSlice;
                    approvedSlice.sliceId == assembled.slice.sliceId and approvedSlice.modelPart == assembled.slice.modelPart
                }
        };
    }

    calc def EveryModelPartPresent {
        doc /* Requires all five model parts, with multiple slices or grouped stages permitted. */
        in ref manifest : UC01AssemblySlice[*];
        attribute parts : UC01ModelPart[*] ordered nonunique =
            manifest->collect { in assembled : UC01AssemblySlice; assembled.slice.modelPart };
        return attribute present : Boolean =
            parts->includes(UC01ModelPart::needsAndUseCases) and parts->includes(UC01ModelPart::requirements) and
            parts->includes(UC01ModelPart::architectureAndInterfaces) and parts->includes(UC01ModelPart::behaviour) and
            parts->includes(UC01ModelPart::verificationCases);
    }

    calc def AssemblyHasCurrentApprovals {
        doc /* Proves exact manifest coverage from the active approvals for all selected work. */
        in ref assembly : UC01Assembly;
        in ref ledger : UC01ReviewLedger;
        in attribute stages : String[*] ordered;
        return attribute complete : Boolean =
            assembly.candidateId != "" and assembly.revision.revisionKey != "" and assembly.revision.fingerprint != "" and
            not stages->isEmpty() and ledger.approved->size() == stages->size() and ledger.revalidate->isEmpty() and
            DistinctText(ledger.approved->collect { in approvalRecord : UC01ApprovedDraft; approvalRecord.reviewedOffer.draft.revision.stageName }) and
            DistinctText(assembly.manifest->collect { in assembled : UC01AssemblySlice; assembled.slice.sliceId }) and
            EveryModelPartPresent(assembly.manifest) and
            ledger.approved->forAll {
                in approvalRecord : UC01ApprovedDraft;
                stages->includes(approvalRecord.reviewedOffer.draft.revision.stageName) and
                    InputsAreApproved(approvalRecord.reviewedOffer.draft, ledger, stages) and
                    DraftIsAssembled(assembly.manifest, approvalRecord.reviewedOffer.draft)
            } and assembly.manifest->forAll {
                in assembled : UC01AssemblySlice;
                SliceIsApproved(ledger.approved, assembled)
            };
    }
}

package SysengUC01FinalContract {
    private import ScalarValues::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Assembly::UC01Assembly;
    private import SysengUC01Checks::*;
    private import SysengUC01Simulation::UC01AgreedScenario;
    private import SysengUC01SimulationBatch::UC01SimulationBatch;

    item def UC01FinalReply {
        doc /* The engineer's confirmation of the evidence presented for completion. */
        item response : UC01ApprovalReply;
        attribute architectureReviewed : Boolean default = false;
        attribute expectedBehaviourConfirmed : Boolean default = false;
        attribute simplicityConfirmed : Boolean default = false;
    }

    item def UC01FinalTraceEvidence {
        doc /* Trace checks observed for this exact candidate and validation attempt. */
        item checked : UC01RevisionBinding;
        attribute attemptId : String default = "";
        attribute sequence : Integer default = -1;
        attribute needsTraceable : Boolean default = false;
        attribute verificationExpected : Boolean default = false;
    }

    item def UC01FinalValidationPlan {
        doc /* Full candidate checks, agreed scenarios and observation inputs. */
        item assembled : UC01Assembly;
        item validation : UC01ValidationAttempt;
        item traceEvidence : UC01FinalTraceEvidence[0..1] default = ();
        attribute agreedIds : String[0..*] ordered;
        item observations : UC01AgreedScenario[0..*] ordered;
        item confirmation : UC01FinalReply[0..1] default = ();
    }

    item def UC01FinalOffer {
        doc /* Exact assembly offered after the current checks and simulations pass. */
        item approvalOffer : UC01ApprovalOffer;
        item assembly : UC01Assembly;
        item modelChecks : UC01CheckResult;
        item traceEvidence : UC01FinalTraceEvidence;
        item simulations : UC01SimulationBatch;
    }

    item def UC01FinalResult {
        doc /* Completion disposition and the final offer presented to the engineer. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item offered : UC01FinalOffer[0..1];
        item checkEvidence : UC01CheckResult[0..1];
        item simulationEvidence : UC01SimulationBatch[0..1];
    }
}

package SysengUC01Final {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Assembly::*;
    private import SysengUC01Checks::ValidateDraftForReview;
    private import SysengUC01SimulationBatch::ExecuteAgreedScenarios;
    private import SysengUC01Approve::AcceptStageApproval;
    private import SysengUC01FinalContract::*;

    action def EvaluateFinalValidation {
        doc /* Verifies the actual assembly, runs agreed scenarios, then requests final engineer approval. */
        in item finalPlan : UC01FinalValidationPlan;
        in item approvedWork : UC01ReviewLedger;
        in attribute stages : String[*] ordered;
        out item finalResult : UC01FinalResult;

        action checkAssembly : ValidateDraftForReview {
            in item :>> candidate = new UC01Draft(draftId = finalPlan.assembled.candidateId,
                revision = finalPlan.assembled.revision,
                slices = finalPlan.assembled.manifest->collect { in assembled : UC01AssemblySlice; assembled.slice },
                inputs = (), inputsObserved = true);
            in item :>> validation = finalPlan.validation;
        }
        action simulate : ExecuteAgreedScenarios {
            in attribute :>> agreedIds = finalPlan.agreedIds;
            in item :>> observations = finalPlan.observations;
            in item :>> fullRevision = finalPlan.assembled.revision;
        }
        action approve : AcceptStageApproval {
            in item :>> presented = finalResult.offered.approvalOffer;
            in item :>> answer = if finalPlan.confirmation->isEmpty() ? () else finalPlan.confirmation.response;
        }
        action inspectPrerequisites {
            assign finalResult := new UC01FinalResult(outcome = UC01Outcome::blocked, reason = "",
                offered = (), checkEvidence = (), simulationEvidence = ());
            if not AssemblyHasCurrentApprovals(finalPlan.assembled, approvedWork, stages) {
                assign finalResult.reason := "the five-part assembly lacks matching current stage approvals";
            } else if approvedWork.attemptIds->includes(finalPlan.validation.attemptId) or
                finalPlan.validation.sequence <= approvedWork.lastValidationSequence {
                assign finalResult.reason := "the final validation attempt must be fresh";
            }
        }
        action collectFinalChecks {
            assign finalResult.checkEvidence := checkAssembly.checkResult;
            if checkAssembly.checkResult.outcome != UC01Outcome::accepted {
                assign finalResult.outcome := checkAssembly.checkResult.outcome;
                assign finalResult.reason := checkAssembly.checkResult.reason;
            } else if finalPlan.traceEvidence->isEmpty() or
                not SameRevision(finalPlan.traceEvidence.checked, finalPlan.assembled.revision) or
                finalPlan.traceEvidence.attemptId != finalPlan.validation.attemptId or
                finalPlan.traceEvidence.sequence != finalPlan.validation.sequence {
                assign finalResult.reason := "trace evidence is missing or not for the current validation attempt";
            } else if not finalPlan.traceEvidence.needsTraceable {
                assign finalResult.reason := "an approved need is not traced to a requirement";
            } else if not finalPlan.traceEvidence.verificationExpected {
                assign finalResult.reason := "a requirement lacks a verification case with an expected result";
            }
        }
        action recordFinalSimulation {
            assign finalResult.simulationEvidence := simulate.finalObservations;
            assign finalResult.reason := simulate.finalObservations.reason;
        }
        action issueFinalOffer {
            assign finalResult.offered := new UC01FinalOffer(
                approvalOffer = new UC01ApprovalOffer(offerId = finalPlan.validation.attemptId,
                    draft = new UC01Draft(draftId = finalPlan.assembled.candidateId,
                        revision = finalPlan.assembled.revision,
                        slices = finalPlan.assembled.manifest->collect {
                            in assembled : UC01AssemblySlice;
                            assembled.slice
                        }, inputs = (), inputsObserved = true)),
                assembly = finalPlan.assembled, modelChecks = checkAssembly.checkResult,
                traceEvidence = finalPlan.traceEvidence, simulations = simulate.finalObservations);
        }
        action confirmFinalReview {
            assign finalResult.reason := approve.answerReason;
            if not approve.acceptedApproval->isEmpty() {
                if not finalPlan.confirmation.architectureReviewed {
                    assign finalResult.reason := "architecture and interfaces were not reviewed against requirements";
                } else if not finalPlan.confirmation.expectedBehaviourConfirmed {
                    assign finalResult.reason := "the engineer has not confirmed expected simulation behaviour";
                } else if not finalPlan.confirmation.simplicityConfirmed {
                    assign finalResult.reason := "the engineer has not confirmed the simplest adequate model";
                }
            }
        }
        action reportComplete {
            assign finalResult.outcome := UC01Outcome::complete;
        } then done;

        first start;
        then inspectPrerequisites;
        succession first inspectPrerequisites then assemblyRoute;
        decide assemblyRoute;
        if finalResult.reason == "" then checkAssembly;
        else done;
        succession first checkAssembly then collectFinalChecks;
        succession first collectFinalChecks then simulationRoute;
        decide simulationRoute;
        if finalResult.reason == "" then simulate;
        else done;
        succession first simulate then recordFinalSimulation;
        succession first recordFinalSimulation then finalOfferRoute;
        decide finalOfferRoute;
        if finalResult.reason == "" then issueFinalOffer;
        else done;
        succession first issueFinalOffer then approve;
        succession first approve then confirmFinalReview;
        succession first confirmFinalReview then completionRoute;
        decide completionRoute;
        if finalResult.reason == "" then reportComplete;
        else done;
    }
}
