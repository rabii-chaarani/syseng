package SysengUC02Verification {
    doc /* UC02 verification plan for R-UC02-01 through R-UC02-11.
           Use controlled model fixtures and observe caller responses,
           request state and saved plans. The criteria below guide the
           next revision of the executable cases.

           VC-UC02-01: Run a first-build request against an earlier revision
           with no code links and vary the configured rule. Pass if the
           plan uses the requested revision and only the configured rule.
           Also request an unavailable revision and, separately, fixtures
           with indeterminate prerequisite order or a task without an
           observable outcome. Pass if each response identifies the revision
           or blocking gap, contains no plan and closes the request. A
           follow-up under the closed ID is refused, and a new request with
           the corrected input returns a plan under a different ID.

           VC-UC02-02: Interleave agent and engineer planning calls. Pass
           if each planning response reaches only its caller.

           VC-UC02-03 and VC-UC02-04: Use two revisions with distinguishable
           outcomes. Submit mixed valid and unresolved selections, then
           correct the unresolved selections under the returned ID. In a
           separate request, start without rules and retry under the
           returned ID after the engineer configures a rule. Pass if the
           first replies identify the unresolved selections or recommend
           configuring rules, respectively, and leave both requests open.
           Both retries must preserve their IDs, original model revisions
           and valid selections. The second retry must use the new rule.

           VC-UC02-05 exercises blocking gaps after all planning inputs
           resolve. Each failure reports the gap and current request ID,
           closes the request, and leaves no generated, saved, or returned
           plan. The closed ID refuses continuation. A fresh request with
           corrected inputs returns a plan under a different ID.

           VC-UC02-06 through VC-UC02-08: Plan selected scenarios that share
           prerequisites and include a scenario task with a missing
           verification reference. Pass if the plan covers exactly the
           selections and their prerequisites, every task has an observable
           outcome, and the plan includes available scenario references and
           identifies the missing reference. Shared interfaces appear as
           prerequisites and precede their dependent tasks.

           VC-UC02-09: Submit the same scenarios in opposite orders, using
           the same revision and resolved rules. Include independent tasks
           and a gap that allows planning. Pass if both plans have identical
           tasks, references, dependencies, gap notes and presented order,
           with distinct request IDs.

           VC-UC02-10 and VC-UC02-11: Observe a successful response and
           attempt another planning call under the returned ID. Pass if
           Syseng saves the request and identical plan under that ID before
           sending the response, closes the request, refuses continuation
           under that ID and accepts a new request under a different ID.

           VC-UC02-13 covers configured rules that fail to resolve and a
           retry using the corrected rules. VC-UC02-14 covers a failed
           pre-return save and a retry after saving becomes available.
           Both are draft cases for the original caller's same-ID retry. */

    private import SysengUC02Execution::*;
    private import SysengSystem::Syseng;
    private import SysengUC02Requirements::*;

    verification def <'VC-UC02-01'> VerifyRequestedRevisionAndConfiguredRules {
        doc /* Use a repository model for a system with no implementation
               or code links. Give a scenario different outcomes in two
               revisions and make the newer revision current. Have the
               engineer configure a rule that selects a prerequisite in
               the earlier revision. Request a plan for that revision and
               scenario. Have the engineer change the rule to select a
               different valid prerequisite and repeat the call.

               Use the old and current revisions in
               `UC02_execution_fixtures.sysml`, with distinguishable observable
               outcomes. Configure the shared-interface rule and request the
               old revision. Change the rules to include the distinct Option
               prerequisite and submit a fresh request with the same revision
               and selection. Compare both first-build plans against
               expectations derived from the old revision and the rule active
               for each call. Observe the selected revision, prerequisite and
               plan reply. */
        subject system : PlanningExercise;

        objective {
            doc /* Both calls return a first-build plan. Both plans use the
                   earlier revision's scenario outcome. The prerequisite
                   each plan lists for the scenario matches the rule
                   configured for that call. */
            verify generateImplementationPlanFromSelectedScenarios;
        }
    }

    verification def <'VC-UC02-02'> VerifyPlanningResponsesReachTheirCallers {
        doc /* Have the AI agent make a planning call with an unresolved
               selection. While that request awaits a follow-up, have the
               engineer update the rules between calls and make a separate
               planning call with a valid selection. Then have the agent
               follow up on its original request with the correction.
               Record the recipient and call for each planning response.
               Observe Syseng between calls.

               Use the agent and engineer dispatches in
               `check_uc02_lifecycle.py` and the Stage 7 caller interface. Open
               the agent request with an unresolved selection, configure rules
               on the engineer channel, obtain a separate engineer plan, and
               continue the agent request. Capture authenticated caller,
               project, response channel and request ID, including an
               observation interval between the planning calls. Only the caller
               of each request receives its planning response. */
        subject system : PlanningExercise;

        objective {
            doc /* Each response goes only to the caller of its planning
                   call. Syseng produces no planning output between calls,
                   including when the engineer updates the rules. */
            verify respondToAgentPlanningCalls;
        }
    }

    verification def <'VC-UC02-03'> VerifyScenarioSelectionCorrection {
        doc /* Use configured rules and acyclic prerequisites. Call with
               one valid and one unresolved scenario selection. Follow up
               on the same request with only the correction to the
               unresolved selection.

               Use Report as the retained selection and X as the unresolved one
               in `UC02_execution_fixtures.sysml`. With rules configured, start
               the call and retain the returned ID. Continue it as the same
               caller with X corrected to Review. Compare the blocker, request
               state and returned tasks with the Report and Review expectation.
               The modeled partial-correction trace also tests that correcting
               one of two unresolved selections leaves the other pending. */
        subject system : PlanningExercise;

        objective {
            doc /* The first response identifies the unresolved selection.
                   The follow-up plan includes the valid original selection
                   and the corrected selection. */
            verify handleUnresolvedScenarioSelections;
        }
    }

    verification def <'VC-UC02-04'> VerifyMissingRuleConfiguration {
        doc /* Start with valid scenario selections and no configured
               rules. Make a planning call. Have the engineer configure
               one rule that adds a known prerequisite without creating a
               cycle. Follow up on the same request.

               Use resolved Report and Review with no rules. Start, check the
               configure-rules advice and lack of plan, then add the
               shared-interface rule as the engineer. Continue on the original
               ID as its owner. Compare the reply and task prerequisites with
               the independently known Shared task and preserve the recorded
               request inputs. This control is exercised in the retry
               sequences. */
        subject system : PlanningExercise;

        objective {
            doc /* The first response recommends configuring rules and
                   contains no plan. The follow-up returns a plan with
                   the prerequisite added by the configured rule. */
            verify reportUnresolvedPlanningRules;
        }
    }

    verification def <'VC-UC02-05'> VerifyBlockingPlanningGaps {
        doc /* Use resolved selections, a resolved revision and a nonempty
               set of resolved rules. Exercise mutually dependent declared
               prerequisites and a resolved rule that introduces mutually
               dependent prerequisites. Use separate fixtures for
               indeterminate ordering and a task without an observable
               outcome. Establish the expected gap for each fixture
               before making the call.

               Observe the reply, request state, candidate generation
               and save attempt. Try continuing each closed request as
               its original caller. Correct the relevant model or rule
               and submit a fresh request for the same selection. Compare
               the returned plan with the expected prerequisite order and
               task outcomes for the corrected inputs. */
        subject system : PlanningExercise;

        objective {
            doc /* Each blocked call reports the expected gap and current
                   request ID, generates, saves and returns no plan, and
                   closes the request. Continuation is refused without
                   reopening the request. The corrected request returns
                   the expected plan under a different ID. */
            verify generateImplementationPlanFromSelectedScenarios;
        }
    }

    verification def <'VC-UC02-06'> VerifyPlanScope {
        doc /* Select two scenarios that share a prerequisite. Give that
               prerequisite a prerequisite of its own. Include an
               unrelated scenario in the model. Make one planning call
               with configured rules.

               Run the first-build scope check in `check_uc02_workflow.py`.
               Request Report and Review once. Set the expected task set before
               the run to Base, Common, Shared, Report and Review. Verify the
               full response membership and the shared and transitive
               prerequisite relationships. Use the other installed fixture
               scenarios as exclusion controls. */
        subject system : PlanningExercise;

        objective {
            doc /* The plan contains exactly the two selected scenarios,
                   the shared prerequisite, and its prerequisite. */
            verify limitPlanToSelectedScenarios;
        }
    }

    verification def <'VC-UC02-07'> VerifyScenarioTaskDetails {
        doc /* Select one scenario with a known observable outcome and one
               referenced action, component, interface, and verification
               case. Request a plan with configured rules.

               Use the old Report scenario and its independently listed outcome
               and Compile, Worker, Shared and Check references. Request its
               implementation plan using configured rules. Inspect the task
               tied to Report and compare its outcome and each reference type
               to the case fixture. Preserve missing-reference notes as
               separately observed evidence where the fixture contains them. */
        subject system : PlanningExercise;

        objective {
            doc /* The plan includes a task for the scenario. The task
                   describes the expected outcome and identifies the
                   expected action, component, interface, and verification
                   case. */
            verify describeScenarioTasks;
        }
    }

    verification def <'VC-UC02-08'> VerifyPrerequisiteOrder {
        doc /* Select two scenarios that depend on a shared interface.
               Request a plan using rules that recognise that dependency.

               Use Report and Review sharing the Shared interface in
               `UC02_execution_fixtures.sysml`. Configure the shared-interface
               rule and request both. Predeclare both edges to Shared and
               compare ordered tasks with the two edges. Record the
               prerequisite fields for each task and Shared's position before
               both scenario tasks. */
        subject system : PlanningExercise;

        objective {
            doc /* Both scenario tasks list the shared interface as a
                   prerequisite. The interface task comes before both
                   scenario tasks. */
            verify orderPlanByPrerequisites;
        }
    }

    verification def <'VC-UC02-09'> VerifyDeterministicPlans {
        doc /* Use two tasks with no dependency between them. Have one
               caller request a plan twice with the same repository model
               revision, scenario selection, and configured rules.

               Run identical first-build requests for the same caller, old
               revision, Report and Review selection and current
               shared-interface rule. Compare both ordered task and reference
               projections, excluding the request identifier from the plan
               projection. Use the reversed-selection model control to check
               stable ordering under the fixture's deterministic rules. */
        subject system : PlanningExercise;

        objective {
            doc /* The two plans contain the same tasks and references in
                   the same order. */
            verify produceDeterministicPlan;
        }
    }

    verification def <'VC-UC02-10'> VerifyRequestAndPlanSavedBeforeReturn {
        doc /* Observe a successful planning call. Record when Syseng
               saves the request and plan and when it returns the plan.
               Inspect the workspace's persisted record for that request.

               Run the save-before-return model trace and Stage 7 planning
               projection. On a deployed fixture, instrument the store, broker
               and authenticated caller independently. Compare the committed
               record and exact plan under its request ID with the received
               successful response. Repeat with interruption before durable
               commit, after durable commit before broker publication, and
               after publication before authenticated receipt. Record the three
               events separately and hold the transport verdict pending where
               plan return under loss requires an earlier-stage decision. */
        subject system : PlanningExercise;

        objective {
            doc /* Syseng saves the record before returning the plan. The
                   record contains the completed request and the exact
                   plan returned to the caller. */
            verify saveCompletedRequestAndPlan;
        }
    }

    verification def <'VC-UC02-11'> VerifyPlanReturnClosesRequest {
        doc /* After a successful plan response, have the same caller send
               a planning follow-up using the completed request ID. Then
               have the caller start a new request using the same model
               revision and scenario selections.

               Use a successful plan and its authenticated owner. Compare the
               completed store record and public reply. Continue with the same
               ID, then submit the same inputs as a new request and compare the
               two replies and states. Require closed-ID refusal with no
               further commit and a successful new plan under a distinct ID.
               Apply the three interruption windows in VC-UC02-10 to the
               separately observed commit, publication and receipt. Hold the
               unresolved reply-loss transport criterion pending. */
        subject system : PlanningExercise;

        objective {
            doc /* Syseng refuses to continue the closed request. The new
                   request returns a plan. */
            verify closeRequestAfterReturningPlan;
        }
    }

    verification def <'VC-UC02-13'> VerifyUnresolvedRuleRetryOnSameRequest {
        doc /* Test with the AI agent and the human engineer as callers.
               Use a resolvable earlier model revision with multiple valid
               scenario selections. Make a newer revision distinguishable
               in the expected plan. Configure a nonempty rule set with
               one rule that resolves and one that cannot be resolved.
               Establish the expected blocker independently. Repair the
               unresolved rule so both rules contribute different observable
               prerequisites for the retained selections and the plan is
               acyclic. Establish the complete expected prerequisites from
               the corrected fixture. Have the original caller retry using
               the returned ID. Observe plan generation, both replies, the
               request state and the inputs used for retry.

               Use the agent and engineer retry sequences. For each role, start
               against the old revision with multiple valid selections and a
               resolvable shared-interface rule plus an unresolved rule target.
               Record the unresolved-rule reply and open state, then repair the
               target so the Option and Shared prerequisites are both required.
               Continue the same ID and compare both prerequisites and old
               outcomes with the fixture. Record the absence of generation on
               the blocked path. */
        subject system : Syseng;

        objective {
            doc /* Pass if unresolved configured rules prevent generation
                   and plan return. The first response identifies the rule
                   resolution blocker, omits the missing-configuration
                   recommendation, carries the current ID and leaves that
                   request open. The original caller's retry continues the
                   same request and returns its plan and ID. The plan
                   reflects the original revision and all valid selections.
                   Its prerequisites match the complete expected set,
                   including the separate effects of both resolved rules. */
            verify generateImplementationPlanFromSelectedScenarios;
            verify reportUnresolvedPlanningRules;
        }
    }

    verification def <'VC-UC02-14'> VerifyFailedSaveRetryOnSameRequest {
        doc /* Test with the AI agent and the human engineer as callers.
               Use a plannable request for an earlier model revision and
               multiple valid selections. Make the completed-plan save
               fail after generation and before the response. Restore
               saving and have the original caller retry with the returned
               ID while a newer revision would give a different plan.
               Observe the candidate, save attempts and outcomes, replies
               and request state in order. Compare the persisted plan and
               completed record with the returned plan and request ID.

               Run the failed-save and restored-save dispatches for both roles.
               At the failure edge record the generated candidate digest, save
               attempt, blocker reply, current ID and open state. Repair only
               the persistence prerequisite. Continue as the same caller and
               compare the retried candidate digest, original selections,
               committed record and received plan. Observe one completed commit
               before return and a closed request after return. Use the
               VC-UC02-10 transport observations for interruptions. */
        subject system : Syseng;

        objective {
            doc /* Pass if the failed save follows generation and targets
                   the candidate for the active request. Its reply reports
                   the save blocker and current ID, withholds the plan and
                   leaves the request open. The retry retains the original
                   ID, revision and all valid selections. Syseng saves the
                   completed request and candidate for that request before
                   returning that exact saved plan with the same ID. It
                   closes the request after returning the plan. */
            verify saveCompletedRequestAndPlan;
            verify closeRequestAfterReturningPlan;
        }
    }
}
