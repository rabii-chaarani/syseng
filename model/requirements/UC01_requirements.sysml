package SysengUC01Requirements {
    private import SysengSystem::Syseng;
    private import SysengUC01::DesignANewSystem;
    private import SysengNeeds::ValidateTheModelAutomatically;
    private import SysengNeeds::EnforceEngineerDefinedAuthorisationRules;
    private import SysengApprovalEvidence::*;
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    requirement <'R-UC01-01'> startFromAProblemStatement {
        doc /* When the engineer provides a problem to solve, syseng shall
               start the needs interview. */
        subject system : Syseng;
    }

    requirement <'R-UC01-02'> captureMinimumNeedsInformation {
        doc /* The needs draft shall record the problem and its context, the
               affected stakeholders, and each need's desired outcome and why
               it matters. Syseng shall capture examples, signs of success,
               known constraints and open questions when available. */
        subject system : Syseng;
    }

    requirement <'R-UC01-03'> buildLaterDraftsFromApprovedDecisions {
        doc /* At each later stage, syseng shall use the approved model and
               ask focused questions about unresolved decisions. The engineer
               may request a dedicated interview or provide supporting
               material. */
        subject system : Syseng;
    }

    requirement <'R-UC01-04'> guideTheStageSequence {
        doc /* Syseng shall guide the engineer through the following default
               sequence. The engineer may set a project-specific order.

               1. Needs
               2. Use cases
               3. Requirements and verification planning
               4. Behaviour, architecture and interfaces
               5. Completed verification cases
               6. Final validation */
        subject system : Syseng;
    }

    requirement <'R-UC01-05'> validateBeforeRequestingStageApproval {
        doc /* Before requesting stage approval, syseng shall run the
               applicable checks on the draft. For component architecture in
               scope, these checks shall detect circular component dependencies
               and components missing a required API. If a check fails, syseng
               shall show the failing rule and affected model elements and
               block approval until the failure is resolved. */
        subject system : Syseng;

        in ref validationEvents : DraftValidationEvent[*] ordered default ();
        in ref approvalStates : DraftApprovalState[1..*] ordered;
        in ref approvalRequests : DraftApprovalRequest[*] ordered default ();

        require constraint allowedApprovalState {
            not approvalStates->isEmpty() and approvalStates->forAll {
                in observed : DraftApprovalState;
                ApprovalStateMatchesValidation(observed, validationEvents)
            }
        }

        require constraint approvalRequestFollowsValidation {
            approvalRequests->forAll {
                in request : DraftApprovalRequest;
                PassingValidationExists(validationEvents, request.draftFingerprint, request.sequence)
            }
        }
    }

    calc def LatestDraftValidation {
        doc /* Selects the latest completed validation events for a draft
               fingerprint before the supplied sequence. */
        in ref validations : DraftValidationEvent[*] ordered;
        in attribute fingerprint : String;
        in attribute beforeSequence : Integer;

        return ref latest : DraftValidationEvent[*] ordered = validations->select {
            in candidate : DraftValidationEvent;
            candidate.draftFingerprint == fingerprint and candidate.sequence < beforeSequence and
            not validations->exists {
                in later : DraftValidationEvent;
                later.draftFingerprint == fingerprint and
                candidate.sequence < later.sequence and later.sequence < beforeSequence
            }
        };
    }

    private calc def PassingValidationExists {
        doc /* Checks that the draft has a single latest validation event
               before the supplied sequence and that the event passed. */
        in ref validations : DraftValidationEvent[*] ordered;
        in attribute fingerprint : String;
        in attribute beforeSequence : Integer;

        ref latest : DraftValidationEvent[*] = LatestDraftValidation(validations, fingerprint, beforeSequence);
        return attribute passed : Boolean = latest->size() == 1 and latest.checksPassed;
    }

    private calc def ApprovalStateMatchesValidation {
        doc /* Compares observed approval availability and displayed findings
               with the latest validation result for the same draft. */
        in ref observed : DraftApprovalState;
        in ref validations : DraftValidationEvent[*] ordered;

        ref latest : DraftValidationEvent[*] = LatestDraftValidation(
            validations, observed.draftFingerprint, observed.sequence);

        return attribute matches : Boolean = latest->size() <= 1 and
            (not observed.approvalAvailable or (latest->size() == 1 and latest.checksPassed)) and
            latest->forAll {
                in latestEvent : DraftValidationEvent;
                latestEvent.checksPassed or (not latestEvent.findings->isEmpty() and latestEvent.findings->forAll {
                    in finding : ValidationFinding;
                    finding.rule != "" and not finding.affectedElements->isEmpty() and
                    observed.displayedFindings->exists {
                        in displayed : ValidationFinding;
                        displayed.rule == finding.rule and finding.affectedElements->forAll {
                            in element : String;
                            displayed.affectedElements->includes(element)
                        }
                    }
                })
            };
    }

    requirement <'R-UC01-06'> bindApprovalToTheReviewedDraft {
        doc /* Syseng shall advance only after the engineer approves the exact
               draft. Any revision to an approved draft requires fresh
               approval. */
        subject system : Syseng;
    }

    requirement <'R-UC01-07'> respondToWithheldApproval {
        doc /* If the engineer withholds approval, syseng shall revise and
               resubmit when feedback is clear, ask a focused question when a
               decision remains open, and identify any earlier approval the
               engineer may need to reopen. */
        subject system : Syseng;
    }

    requirement <'R-UC01-08'> reassessDependentStages {
        doc /* When an earlier approved draft changes, syseng shall identify
               the affected later stages, revalidate them and request fresh
               approval for those stages. */
        subject system : Syseng;
    }

    requirement <'R-UC01-09'> simulateAtFinalValidationOrOnRequest {
        doc /* Syseng shall run the agreed simulations during final validation
               once the full model is assembled. Syseng shall also run a
               simulation earlier when the engineer requests one. */
        subject system : Syseng;
    }

    requirement <'R-UC01-10'> completeWithAValidatedModel {
        doc /* Syseng shall report completion only when all of these conditions
               are met.

               - All five model parts are present and approved.
               - The full set of model checks passes.
               - Every approved need traces to requirements, and each
                 requirement has a verification case with an expected result.
               - The engineer has reviewed the architecture and interfaces
                 against the requirements and constraints.
               - The engineer has confirmed that the agreed simulations show
                 the expected behaviour and that the model is the simplest
                 one that captures it. */
        subject system : Syseng;
    }

    requirement <'R-UC01-11'> enforceAgentEditAuthorisation {
        doc /* Before writing an agent-proposed edit to the working model,
               syseng shall evaluate the human engineer's authorisation rules
               for the affected model elements and proposed modelling patterns.
               A write requires an applicable allow rule. For each matching
               prohibition, the engineer must have defined an explicit
               exception to that prohibition that applies to the edit.
               Syseng shall report denials to the agent and leave the
               working model unchanged. */
        subject system : Syseng;

        in attribute hasApplicableAllowRule : Boolean;
        in attribute matchingProhibitions : String[*] ordered {
            doc /* Identifiers of the prohibitions that match this edit. */
        }
        in attribute exceptedProhibitions : String[*] ordered {
            doc /* Identifiers of prohibitions covered by an engineer-defined
                   exception that applies to this edit. */
        }
        in attribute workingModelChanged : Boolean;

        require constraint modelChangeRequiresPermission {
            not workingModelChanged or (hasApplicableAllowRule and matchingProhibitions->forAll {
                in prohibitionId : String;
                exceptedProhibitions->includes(prohibitionId)
            })
        }
    }

    dependency uc01RequirementTrace from
        startFromAProblemStatement,
        captureMinimumNeedsInformation,
        buildLaterDraftsFromApprovedDecisions,
        guideTheStageSequence,
        validateBeforeRequestingStageApproval,
        bindApprovalToTheReviewedDraft,
        respondToWithheldApproval,
        reassessDependentStages,
        simulateAtFinalValidationOrOnRequest,
        completeWithAValidatedModel,
        enforceAgentEditAuthorisation
        to DesignANewSystem;

    dependency automaticValidationNeed from validateBeforeRequestingStageApproval
        to ValidateTheModelAutomatically;
    dependency editAuthorisationNeed from enforceAgentEditAuthorisation
        to EnforceEngineerDefinedAuthorisationRules;
}
