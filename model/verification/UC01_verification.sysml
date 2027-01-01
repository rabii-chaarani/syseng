package SysengUC01Verification {
    private import SysengSystem::Syseng;
    private import SysengUC01::DesignANewSystem;
    private import SysengUC01Requirements::*;
    private import SysengApprovalEvidence::*;
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import VerificationCases::*;

    doc /* Approved verification cases for UC01. VC-UC01-05 evaluates state
           and event observations from its exercise. */

    verification def <'VC-UC01-01'> VerifyNeedsInterviewStarts {
        doc /* Give syseng a problem to solve. Start a new design without
               an existing model, model protection rules or managed
               protection enrollment. Repeat from a read-only project
               containing an unrelated model. Use the normal installed
               runtime for both runs.

               Replay `missingProblem` and `prefix` with
               `check_uc01_workflow.py`. For a system run, use a fresh project
               and send the problem "Import a survey file" through
               `syseng_design`. Capture the first engineer prompt and approval
               state. The problem starts the needs interview. With the problem
               omitted, expect a request for it and no draft or review offer. */
        subject system : Syseng;

        objective {
            doc /* Syseng starts the needs interview. */
            verify startFromAProblemStatement;
        }
    }

    verification def <'VC-UC01-02'> VerifyNeedsInformationCapture {
        doc /* Provide the interview information, including optional details.
               Repeat with a required detail missing.

               Use the `emptyContext`, `unpaired` and `prefix` controls in
               `check_uc01_workflow.py`. In a fresh engineer interview, enter
               distinct values for the problem, context, stakeholders, each
               outcome and its rationale, and the optional fields declared for
               the request. Compare the exact offered draft with that input
               list. Repeat with an optional field absent, an empty required
               context, and an outcome with no rationale. Record the
               missing-information prompt and absence of an approval offer in
               each required-field run.

               Submit a standalone Needs draft through syseng_design.
               Include an unresolved reference. Check the finding and the
               absence of an approval offer. Correct the reference and
               resubmit. Verify the passing result and the exact draft
               fingerprint presented through the engineer review channel.
               Withhold approval and revise the draft. Confirm the earlier
               decision cannot approve the revision. Validate the revision
               and have the engineer approve only the new offer.

               In both project settings, monitor filesystem operations and
               calls to model protection throughout the interview, drafting,
               validation and review. Require no attempted write to the
               project and no protection operation. Compare the repository
               and any existing model before and after each run. */
        subject system : Syseng;

        objective {
            doc /* The approval draft contains the problem and its context,
                   affected stakeholders, and each need's outcome and
                   rationale. Syseng captures optional details when supplied
                   and asks for missing required information before requesting
                   approval. */
            verify captureMinimumNeedsInformation;
        }
    }

    verification def <'VC-UC01-03'> VerifyUseOfApprovedDecisions {
        doc /* Start a later stage with approved decisions and an open
               question. Exercise the optional interview and supply
               supporting material.

               Replay `interviewProvided`, `interviewMissing`, `openDecision`
               and `inputForged` with `check_uc01_workflow.py`. On an approved
               Needs revision, open the next stage with one unresolved choice.
               Supply distinct evidence once in the optional interview and once
               as supporting material. Record the read set, prompts and draft
               references against the prior approval record. An omitted or
               stale approved input cannot yield an offer and the prompt
               identifies the unresolved choice.

               Repeat after use-case approval in autonomous mode. Resolve an
               in-scope choice without an engineer prompt. Try a change outside the
               authorised scope, then repeat without approval points.
               Require both attempts to block until scope is authorised. */
        subject system : Syseng;

        objective {
            doc /* In human mode Syseng uses approved decisions, asks about the open
                   question and supports both optional ways of gathering
                   information. */
            verify buildLaterDraftsFromApprovedDecisions;
        }
    }

    verification def <'VC-UC01-04'> VerifyStageSequence {
        doc /* Run with the default stage order and with an order set by
               the engineer.

               Run `defaultOrder`, `multipleSlicesPerPart` and `wrongOrder` in
               `check_uc01_workflow.py`. Begin a fresh project on the default
               sequence and record each offered stage, including verification
               planning during requirements. Repeat with the engineer-selected
               Needs, Use cases, Design and Final validation sequence from the
               fixture. Compare the offer order and stage receipts to the
               selected sequences, then submit a reordered step as the refusal
               control.

               Start UC01 from the agent host through syseng_design on the
               MCP server. Reject a GUI request to initiate a design. Open
               the resulting model and repeat the following checks with a
               model from a scoped UC14 examination. Check the human
               default, then choose autonomous mode. Compare the displayed
               mode, stage, revision, pending decisions and findings with the
               recorded run at each transition. Change each preset to select
               architecture only and complete the workflow. Require exactly
               one human decision at architecture and automatic decisions
               elsewhere. Then explicitly clear every point. Check
               the saved selection after reopening the project. An agent
               edit or a malformed selection must not change that selection.
               A new project without settings still requires every review.

               Check the twelve design steps in map, list and search.
               Both Behaviour children must share their parent heading.
               Withhold 5.1 and require no start of 5.2. Approve the
               current order and verify 5.2 can proceed. Check planning
               and implementation follow validation. Invalidate the model
               or plan, then deny write permission with no reviews selected.
               Each must block dependent work. A test failure blocks
               implementation completion. */
        subject system : Syseng;

        objective {
            doc /* Syseng follows the selected order. In the default order,
                   verification planning begins during requirements. */
            verify guideTheStageSequence;
        }
    }

    verification def <'VC-UC01-05'> VerifyValidationBeforeApproval {
        doc /* Run this case separately for a circular component dependency
               and for a component missing a required API. In each run,
               submit a draft with only that defect, then submit the corrected
               draft. Capture validation results, workflow states and approval
               requests for both submissions. Supply the two fingerprints and
               the expected failed rule and affected elements independently
               of the captured observations.

               Run the `cycle`, `api` and `corrected` fixtures and the verdict
               controls. Use ComponentA and ComponentB to predeclare the
               expected cycle and missing-API findings. Record each submitted
               fingerprint, the validation event, displayed finding and
               affected elements, and the approval state. After the correction,
               check that the ordered passing validation precedes the offer for
               the corrected fingerprint. Substitute a wrong rule or incomplete
               capture to exercise the evaluator.

               In each mode, interrupt a check and present a pass from a prior
               revision. Neither input may advance the stage or offer
               approval. On a later autonomous stage, submit a current draft
               with a known defect. Require a failure finding, no decision
               and no advancement. Correct the defect and require automatic
               advancement only after a fresh passing check. */
        subject system : Syseng;

        in attribute captureComplete : Boolean = false {
            doc /* The exercise captured the required states and events for
                   both draft submissions. */
        }
        in attribute failingDraftFingerprint : String = "";
        in attribute correctedDraftFingerprint : String = "";
        in attribute expectedRule : String = "";
        in attribute expectedElements : String[*] ordered = ();
        in ref validationEvents : DraftValidationEvent[*] ordered = ();
        in ref approvalStates : DraftApprovalState[*] ordered = ();
        in ref approvalRequests : DraftApprovalRequest[*] ordered = ();

        ref failingState : DraftApprovalState[0..1] = approvalStates->select {
            in observed : DraftApprovalState;
            observed.draftFingerprint == failingDraftFingerprint
        }->last();
        ref correctedState : DraftApprovalState[0..1] = approvalStates->select {
            in observed : DraftApprovalState;
            observed.draftFingerprint == correctedDraftFingerprint
        }->last();

        ref failingValidation : DraftValidationEvent[*] = if failingState->isEmpty() ? ()
            else LatestDraftValidation(validationEvents, failingDraftFingerprint, failingState.sequence);
        ref correctedValidation : DraftValidationEvent[*] = if correctedState->isEmpty() ? ()
            else LatestDraftValidation(validationEvents, correctedDraftFingerprint, correctedState.sequence);

        objective {
            doc /* For each defect, syseng shows the failing rule and affected
                   model elements and blocks approval. The approval request
                   follows a passing validation of the corrected draft. */
            verify validateBeforeRequestingStageApproval;
        }

        return verdict : VerdictKind =
            if not captureComplete or failingDraftFingerprint == "" or correctedDraftFingerprint == "" or
               expectedRule == "" or expectedElements->isEmpty() or failingState->isEmpty() or correctedState->isEmpty() or
               failingValidation->isEmpty() or correctedValidation->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(
                validateBeforeRequestingStageApproval(system = system,
                    validationEvents = validationEvents, approvalStates = approvalStates,
                    approvalRequests = approvalRequests) and
                failingDraftFingerprint != correctedDraftFingerprint and
                failingState.sequence < correctedState.sequence and
                not failingState.approvalAvailable and correctedState.approvalAvailable and
                failingValidation->exists {
                    in validation : DraftValidationEvent;
                    not validation.checksPassed and validation.findings->exists {
                        in finding : ValidationFinding;
                        finding.rule == expectedRule and expectedElements->forAll {
                            in element : String;
                            finding.affectedElements->includes(element)
                        }
                    }
                } and
                not approvalRequests->exists {
                    in failingRequest : DraftApprovalRequest;
                    failingRequest.draftFingerprint == failingDraftFingerprint
                } and
                approvalRequests->exists {
                    in correctedRequest : DraftApprovalRequest;
                    correctedRequest.draftFingerprint == correctedDraftFingerprint and
                    failingState.sequence < correctedRequest.sequence
                });
    }

    verification def <'VC-UC01-06'> VerifyApprovalOfTheExactDraft {
        doc /* Try to advance before approval. Approve the draft, then
               revise it.

               Replay `staleReply`, `choiceMissing`, `successful` and
               `correctionAccepted` with `check_uc01_workflow.py`. Submit a
               readable draft, attempt advancement before a decision, then
               approve its exact offer through the engineer review channel.
               Submit a changed draft and replay the previous decision. Compare
               draft fingerprints, offer IDs and approval ledger before and
               after each action. Only the exact current decision advances its
               draft.

               With each unchanged preset, withhold the first two decisions
               separately and verify no advancement. After both are approved,
               require fresh human decisions in human mode and automatic
               decisions in autonomous mode. Compare every recorded origin,
               revision and input with the actual decision. Change the
               selection after an offer and replay the obsolete decision.
               Neither the offer nor its reply may advance the project.
               Add a review immediately before an automatic decision commits.
               Reject the stale attempt, request the newly selected review
               and verify the recorded decision cites the current policy. */
        subject system : Syseng;

        objective {
            doc /* Each exact revision requires a current decision from the
                   authority for its stage and mode. */
            verify bindApprovalToTheReviewedDraft;
        }
    }

    verification def <'VC-UC01-07'> VerifyResponseToWithheldApproval {
        doc /* Withhold approval and exercise each feedback scenario. Give
               clear corrections, leave a decision unresolved, and give
               feedback that affects an earlier approval.

               Start with the current Design offer. Run `correctWithholding`,
               `correctionAccepted`, `unresolvedWithholding`,
               `reopenBeforeCommit` and `declineReopenBeforeCommit` with
               `check_uc01_workflow.py`. In separate product attempts, submit
               the known correction, an unanswered choice and feedback tied to
               the earlier Requirements offer. Compare the next prompt or draft
               and the approval ledger with the expected branch. The earlier
               approval remains in force until the engineer reopens it. */
        subject system : Syseng;

        objective {
            doc /* Syseng applies clear corrections and resubmits the draft,
                   asks a focused question about an unresolved decision, or
                   flags the earlier decision for the engineer to decide
                   whether to reopen, according to the feedback. */
            verify respondToWithheldApproval;
        }
    }

    verification def <'VC-UC01-08'> VerifyReassessmentOfDependentStages {
        doc /* Revise an earlier approved draft with known dependencies on
               some later stages.

               Use `awaitingDependentReview`, `reopenedAndReapproved` and
               `validationReadSetStale` in `check_uc01_workflow.py`. Approve
               Requirements, dependent Behaviour and Interfaces, and an
               independent Verification stage linked only to Needs. Reopen and
               change Requirements. Capture invalidation, validation read sets
               and new offers. Expect the Behaviour and Interfaces
               reassessments, the same independent Verification approval and
               refusal of stale validation evidence.

               Repeat in autonomous mode. In-scope later changes trigger fresh
               automatic checks and decisions for affected stages only. Change
               an approved use case and require renewed human review before
               its dependants advance. Add an approval point for a previously
               automatic decision. Require human review there and reassess
               its dependants. Unrelated decisions retain their original
               attribution. */
        subject system : Syseng;

        objective {
            doc /* Syseng revalidates and repeats decisions for only
                   the later stages affected by the change. */
            verify reassessDependentStages;
        }
    }

    verification def <'VC-UC01-09'> VerifySimulationTiming {
        doc /* Run final validation on the full model. In a separate run,
               have the engineer request a simulation earlier.

               Run `successful`, `earlySuccess` and `earlyAgentRequest` in
               `check_uc01_workflow.py`. Use the same small scenario with an
               independently listed action and output. Complete assembly once
               and record the scheduled simulation event after it. In fresh
               runs before assembly, submit an engineer request and an agent
               request for that scenario. Record caller, trace start and
               result. Only the authorized early request starts the early
               scenario.

               For a standalone design in human mode, retain the assembly and
               ordered stage decisions. Start with no selected scenario, then
               select two with distinct inputs and independently specified
               expected results. Agree to only one. Require the engineer to
               see the outstanding selection or scenario, the agent to see
               agreement status, and no final run or final offer in either
               case.

               Compare the protected presentation with the current design,
               assembly, scenario, inputs and expected behaviour. Reject agent
               selection and decisions. Exercise foreign design, stale
               assembly, changed terms, ambiguity, decline, cancellation,
               correction and failure before recording. Require no new
               agreement, an observable outcome and a fresh review for
               outstanding terms.

               Interrupt before and after recording agreement. On restart
               require readback before another decision, retaining a recorded
               agreement exactly once. Correct only the scenario terms and
               require fresh agreement without changing stage approvals. Agree
               to every selected scenario and check each runs against the
               reviewed assembly. Require a separate engineer acceptance after
               the runs. Compare all ordinary stage decisions with the
               originals after every exercise.

               With scenario review off require an in-scope selection without a human
               prompt. Capture the inputs and independent expectations before
               execution. Change the assembly or terms and verify the previous
               run cannot count. With no selection or an incomplete or
               mismatched result, completion must remain blocked. */
        subject system : Syseng;

        objective {
            doc /* Scheduled simulation runs during final validation once
                   the model is assembled. An earlier run starts on the
                   engineer's request. */
            verify simulateAtFinalValidationOrOnRequest;
        }
    }

    verification def <'VC-UC01-10'> VerifyCompletionConditions {
        doc /* Exercise final acceptance with each completion condition
               missing in turn, then with all conditions met.

               Run the missing-artifact, stale-whole-check, trace, simulation
               and final-review controls and `successful` in
               `check_uc01_workflow.py`. In the product fixture, independently
               enumerate the five artifact parts, need and case traces, agreed
               runs and review confirmations. Start from all present and
               suppress each mandatory condition in its own run. Compare the
               completion reply and final offer, and restore the condition
               before the next control.

               Repeat without final approval. Honour all other selected
               reviews and require no final confirmation. Require current
               design and simplicity assessments, successful simulations and
               an explicitly automatic verdict. Missing or stale evidence
               blocks completion in both modes. */
        subject system : Syseng;

        objective {
            doc /* Syseng reports completion only once all five parts are
                   current, the full set of model checks passes,
                   each approved need traces to requirements, and each
                   requirement has a case with an expected result. With final
                   review selected the engineer has reviewed design and interfaces
                   against requirements and constraints and confirmed that
                   the agreed simulations show the expected behaviour and
                   the model is the simplest one that captures it. */
            verify completeWithAValidatedModel;
        }
    }

    verification def <'VC-UC01-11'> VerifyAgentEditAuthorisation {
        doc /* Exercise the separate operation that edits an existing
               working model. Submit edits with no matching rule, with an
               allow rule alone, and with an allow rule plus a matching
               prohibition on a restricted element or modelling pattern.
               Test conflicts with no exception, an exception for a different
               prohibition or edit, and an exception covering the conflict.
               For multiple matching prohibitions, test partial and complete
               exception coverage. Also test an exception without an allow
               rule. Record the decision and compare the working model before
               and after each submission.

               Run the `policies` fixtures and their requirement observations
               in `check_uc01_workflow.py`. Use a disposable model with one
               named element and a distinct change to it. Configure each allow,
               prohibition and exception combination before submitting the
               exact edit. Compare revision identity and content before and
               after the call and capture the reply to the agent. Verify the
               permitted control writes exactly the expected edit and every
               denial retains the prior model. */
        subject system : Syseng;

        objective {
            doc /* An authorised edit has a matching allow rule and an
                   applicable exception for every matching prohibition.
                   Syseng reports each denied edit to the agent and leaves
                   the working model unchanged. */
            verify enforceAgentEditAuthorisation;
        }
    }

    verification def <'VC-UC01-E2E'> VerifyTheCompleteDesignWorkflow {
        doc /* Start with a fixed problem and work through the default
               workflow using scripted engineer and agent responses and
               scripted approval decisions. Run real model checks and
               simulation against a small SysML v2 model with agreed
               expected behaviour.

               Use the `successful` trace as workflow evidence. For the product
               run, start a new design without an existing model, edit policy
               or managed model-protection enrollment. Submit the survey
               import problem through syseng_design. Observe the interview
               and the captured Needs information. Use the separate engineer
               review channel for decisions. Monitor the project throughout
               and compare it before and after the run. Require no project
               writes and no model protection operations. Then
               script distinct engineer and agent replies for each default
               stage. Approve each exact offer, assemble the five artifact
               parts, run the actual model checks, and exercise a scenario with
               an independently scripted input and expected output. Preserve
               the assembled model, validation and simulation observations, and
               stage and final approval receipts. Compare each receipt to the
               reviewed fingerprint and the final outcomes to the independent
               expected results.

               Run one small complete system from both starting points in each
               mode. Compare all four runs against the same independently
               specified outcomes. Human mode must retain separate scenario
               agreement and final acceptance. Autonomous mode must request
               approval only at needs and use cases. Inspect the resulting
               model, traces and decision history in the workspace.

               Repeat with only scenario agreement selected, then only
               final acceptance, then neither and no stage approvals.
               Check for exactly the selected prompts and automatic decisions
               everywhere else. An unexpected simulation result must block
               completion even with no approvals. */
        subject system : Syseng;

        objective {
            doc /* Syseng completes the default workflow and produces the
                   full model, results from the checks and simulation, and
                   decisions tied to the exact drafts and selected mode. */
            verify startFromAProblemStatement;
            verify captureMinimumNeedsInformation;
            verify completeWithAValidatedModel;
        }
    }

    dependency endToEndUseCase from VerifyTheCompleteDesignWorkflow to DesignANewSystem;
}
