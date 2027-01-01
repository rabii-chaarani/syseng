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
        doc /* The agent host shall start the needs interview through the
               syseng_design MCP tool when the engineer supplies a problem.
               The graphical workspace shall not initiate a design. A new design shall require neither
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
        doc /* At each later stage, Syseng shall use the current accepted
               model and resolve choices within the authorised scope. It
               shall identify missing information and ask focused questions
               when a choice cannot be resolved. The engineer
               may request a dedicated interview or provide supporting
               material. */
        subject system : Syseng;
    }

    requirement <'R-UC01-04'> guideTheStageSequence {
        doc /* Syseng shall display the model from either workflow in one
               graphical workspace. Both shall default to human
               approval and offer autonomous mode. The workspace shall show
               the current stage, revision, approval points, pending decisions
               and findings. Human approval shall initially select all stages,
               scenario agreement and final acceptance. Autonomous mode shall
               initially select needs and use cases. Only the authenticated
               engineer may change the project selection. Both presets shall
               allow any subset, including an explicitly empty selection.
               Missing or invalid settings shall never imply no approvals.
               The engineer may set a project-specific order that preserves
               the selected reviews and final validation. The graphical
               workspace shall display twelve design steps. Behaviour
               groups 5.1 Workflow order and 5.2 Model workflow state
               machine. Each is independently selectable for approval.
               Step 5.2 requires current acceptance of 5.1. Scenario
               agreement is a separate decision within final validation.

               After validation, Planning Implementation shall use UC02
               for the exact validated revision. Implementation requires
               a current saved plan, an authorised target revision and
               passing tests before completion. Approval selection shall
               never grant write access. The standalone CLI pilot retains
               its existing default groups.

               1. Needs
               2. Use cases
               3. Requirements and verification planning
               4. Behaviour, architecture and interfaces
               5. Completed verification cases
               6. Final validation */
        subject system : Syseng;
    }

    requirement <'R-UC01-05'> validateBeforeRequestingStageApproval {
        doc /* Before requesting approval or advancing automatically, Syseng
               shall block on failed, incomplete or stale checks and run the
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
        doc /* At each selected point Syseng shall require the authenticated
               engineer's decision on the exact checked revision. At all
               other points it shall decide automatically within authorised
               scope after all applicable checks pass. Before recording a
               decision Syseng shall recheck the project selection, revision
               and inputs. It shall retain these with the decision and its
               human or automatic origin. A revised draft requires a fresh
               decision. */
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
               affected later stages, invalidate their stale decisions and
               evidence, revalidate them and repeat their applicable decisions.
               A change outside authorised scope shall block advancement.
               A new approval selection shall retire pending offers and
               reopen automatic decisions now requiring human review and
               their affected dependants. Syseng shall preserve unrelated
               decisions and the original decision history. */
        subject system : Syseng;
    }

    requirement <'R-UC01-09'> simulateAtFinalValidationOrOnRequest {
        doc /* Syseng shall run the selected simulations during final validation
               once the full model is assembled. Syseng shall also run a
               simulation earlier when the engineer requests one.

               In both modes Syseng shall require at least one scenario.
               Each scenario, its inputs and independently specified expected
               behaviour shall be fixed for the current assembly before
               execution. Syseng shall show the expected and observed results.
               Missing evidence, changed terms or assembly, an incomplete run
               or an unexpected result shall block completion until resolved.

               When scenario approval is unselected Syseng shall select
               scenarios within scope and record their terms automatically.
               Otherwise the following protected review applies.

               Once all ordinary stage decisions are current, Syseng shall
               tell the engineer when no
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
               Scenario agreement shall not grant final acceptance. */
        subject system : Syseng;
    }

    requirement <'R-UC01-10'> completeWithAValidatedModel {
        doc /* Syseng shall report completion only when all of these conditions
               are met.

               - All five model parts are present with current decisions
                 under the selected mode.
               - The full set of model checks passes.
               - Every approved need traces to requirements, and each
                 requirement has a verification case with an expected result.
               - The architecture and interfaces have been assessed against
                 requirements and constraints, all selected simulations show
                 the expected behaviour and the design has been assessed
                 for simplicity. When final approval is selected the engineer
                 shall confirm these findings and accept the exact assembly
                 after simulation. Otherwise Syseng shall record an automatic
                 verdict. This choice is independent of scenario agreement. */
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
