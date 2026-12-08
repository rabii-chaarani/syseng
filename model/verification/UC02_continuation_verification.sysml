package SysengUC02ContinuationVerification {
    private import SysengSystem::Syseng;
    private import SysengUC02Requirements::*;

    verification def <'VC-UC02-15'> VerifyPlanningInputAbortPreservesAcceptedState {
        doc /* Use an instrumented Syseng integration test with independently
               observed caller, planning and store events. Cover an initial
               call, a correction of an open request with at least one valid
               selection, and an open rule retry. Exercise both caller roles.

               For each applicable route, separately interrupt revision
               evidence acquisition, current-rule reading and rule resolution.
               Exercise both a failed exchange and a result whose request,
               authenticated scope, revision or rule configuration differs
               from the admitted call. Include a correction whose selections resolve
               before rule evidence aborts. Observe whether an initial call
               creates an accepted, pending or durable planning request.
               For each continuation capture the whole accepted record and
               pending route before and after, including identity, owner,
               project, original revision and selections. Observe the durable
               record separately. Count plan-save attempts and commits.

               Repeat the same call with the fault still present. After
               restoring authoritative evidence, resubmit each continuation
               as the original caller on the original ID. Compare the plan
               against independently known revision, selections and current
               configured rules. */
        subject system : Syseng;

        objective {
            doc /* Each aborted attempt reports an operation error only to
                   its caller. An aborted initial call creates no accepted
                   or pending request and no durable planning record. An
                   aborted continuation makes zero changes to the whole
                   accepted record, pending route and durable record. Each
                   attempt generates and returns no plan, makes no plan-save
                   attempt and adds zero completed plan commits. The reply
                   asserts none of the domain outcomes for unavailable
                   revisions, unresolved selections, empty configurations
                   or unresolved rules. The healthy retry keeps the same
                   ID and revision, retains all valid selections, applies
                   an evaluable correction and uses the engineer's current
                   rules when rule evaluation is reached. */
            verify generateImplementationPlanFromSelectedScenarios;
            verify respondToAgentPlanningCalls;
            verify handleUnresolvedScenarioSelections;
            verify reportUnresolvedPlanningRules;
            verify saveCompletedRequestAndPlan;
        }
    }

    verification def <'VC-UC02-16'> VerifyAuthoritativePlanningInputOutcomes {
        doc /* Use authenticated integration tests with independently known
               revision contents, scenario selections and configured rules.
               Exercise authoritative revision absence on an initial call
               and on correction and rule-retry routes where the exact
               pinned revision evidence is required and accepted evidence
               cannot supply it. Use a provider result that establishes the
               exact requested or pinned revision is unavailable. Contrast
               it with a revision reference that moved while its original
               immutable snapshot stayed available and with an apparent
               absence from the wrong provenance in VC-UC02-15. After each
               authoritative absence, continue the same ID, then start a
               fresh request with available inputs.

               On an available earlier revision, exercise an unresolved
               selection alongside a valid selection, a confirmed empty rule
               configuration and a confirmed rule resolution blocker. Supply
               valid corrections or change the authoritative rule configuration
               between calls. Use distinguishable newer model contents and
               rule effects. Observe reply, state, rule set used and completed
               plan commit count. */
        subject system : Syseng;

        objective {
            doc /* Authoritative revision absence identifies the requested
                   revision, produces no plan and closes the active request.
                   The same ID is refused without a completed plan commit.
                   A fresh request with available inputs returns its expected
                   plan under a distinct ID. A moved reference leaves the
                   available pinned snapshot usable on the original ID.

                   Confirmed unresolved selections, empty configuration and
                   rule resolution blockers produce their respective typed
                   replies on the active ID, leave the request open and
                   commit no plan. An evaluable correction applies only to
                   the unresolved selections on the original revision and
                   preserves the valid ones. A rule retry retains the same
                   ID, original revision and valid selections and uses the
                   current configuration. With valid inputs the expected
                   plan is saved and returned on that original ID. */
            verify generateImplementationPlanFromSelectedScenarios;
            verify handleUnresolvedScenarioSelections;
            verify reportUnresolvedPlanningRules;
        }
    }

    verification def <'VC-UC02-17'> VerifySaveRetryAndEstablishedClosure {
        doc /* Run an instrumented authenticated continuation test for both
               caller roles. Establish a confirmed failed save of a known
               candidate. Record the candidate and its original inputs,
               blocker reply, active ID and open state. Repeat the attempt
               with saving still blocked. Change the current rules and
               repository revision so recomputation would differ. Restore
               saving and retry as the original caller under the same ID.
               In a separate control, restore saving while planning-input
               evidence is unavailable and perform the same retry.
               Capture the store, broker publication, authenticated receipt
               and accepted lifecycle state independently. Count revision
               acquisition, current-rule reads and rule resolution for the
               save retries and closed-ID follow-ups separately from
               retained-record lookup.

               After the successful control establishes closure with receipt,
               continue as the same caller with that ID. Compare store and
               accepted state before and after. Reconnect as the authenticated
               owner with the original ID and project after the live receiver
               is unavailable. Establish the exact durable completed record
               and prior accepted closure independently before this control.
               Also exercise the same owner and ID while planning-input
               evidence is unavailable.
               VC-UC02-10 and VC-UC02-11 retain the separate interruption
               windows before commit, after commit before publication, and
               after publication before receipt. Hold the native transport
               verdict pending where the meaning of return under loss
               requires an earlier-stage decision. */
        subject system : Syseng;

        objective {
            doc /* The confirmed failed saves report a blocker with the
                   original ID, keep the exact candidate private and the
                   request open, and add zero commits. The restored retry saves
                   the exact retained candidate and original request under
                   that ID in one durable commit. The broker publishes the
                   matching plan after commit and the request reaches accepted
                   closure after publication in the successful control.
                   The authenticated owner receives that exact plan and ID.
                   Closed-ID follow-ups, including the reconnect backed by
                   the established durable record, return a refusal on that
                   ID, withhold the plan, preserve the completed record and
                   add zero commits. The retained save retries and known-closed
                   follow-ups perform zero revision acquisitions, current-rule
                   reads or rule resolutions, including with evidence unavailable. */
            verify respondToAgentPlanningCalls;
            verify saveCompletedRequestAndPlan;
            verify closeRequestAfterReturningPlan;
        }
    }
}
