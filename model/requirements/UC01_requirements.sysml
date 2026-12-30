package SysengUC01Requirements {
    private import SysengSystem::Syseng;
    private import SysengUC01::DesignANewSystem;
    private import SysengNeeds::ValidateTheModelAutomatically;
    // Preserve existing references to the separate model edit rule.
    public import SysengModelEditRequirements::enforceAgentEditAuthorisation;
    private import SysengApprovalEvidence::*;
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    requirement <'R-UC01-01'> startFromAProblemStatement {
        doc /* When the engineer provides a problem to solve, syseng shall
               start the needs interview. A new design shall require neither
               an existing model nor a model protection policy. */
        subject system : Syseng;
    }

    requirement <'R-UC01-02'> captureMinimumNeedsInformation {
        doc /* The needs draft shall record the problem and its context, the
               affected stakeholders, and each need's desired outcome and why
               it matters. Syseng shall capture examples, signs of success,
               known constraints and open questions when available.

               Syseng shall accept a new SysML v2 draft from the agent and
               support its revision, validation and review independently
               of any existing working model. These steps shall not modify
               an existing working model. */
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
               simulation earlier when the engineer requests one.

               The following obligations apply only to standalone designs.

               Once the engineer has approved every ordinary stage in the
               design’s schedule, Syseng shall tell the engineer when no
               scenario is selected or which selected scenarios lack current
               agreement. Syseng shall let the agent see whether agreement is
               outstanding. The agent shall have no authority to select or
               agree to scenarios on the engineer’s behalf.

               Syseng shall let the authenticated engineer select a scenario
               for separate protected review. Before accepting a decision,
               Syseng shall show the engineer the design, its current approved
               assembly, the exact scenario and inputs, and the independently
               specified expected behaviour. Syseng shall record agreement
               only when the authenticated engineer explicitly agrees and the
               reviewed assembly and terms are still current and unambiguous.

               If the engineer declines, cancels or requests corrections, or
               if the review fails, becomes stale or is ambiguous before
               agreement is recorded, Syseng shall leave the affected
               agreement outstanding, report the outcome to the engineer and
               allow a fresh review. If an interruption leaves the outcome
               unknown, Syseng shall establish and report the recorded outcome
               before accepting another decision. A lost response shall
               preserve any recorded agreement.

               Correcting scenario terms shall require fresh agreement for the
               changed terms and preserve the recorded stage decisions. An
               agreement for another design, assembly or set of terms shall
               not count.

               Syseng shall block final validation until at least one scenario
               is selected and every selected scenario has current agreement.
               Scenario agreement shall not grant final acceptance. Syseng
               shall require a separate engineer decision after the agreed
               simulations run. */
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
        completeWithAValidatedModel
        to DesignANewSystem;

    dependency automaticValidationNeed from validateBeforeRequestingStageApproval
        to ValidateTheModelAutomatically;
}
