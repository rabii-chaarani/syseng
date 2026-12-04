package SysengUC02Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengNeeds::GenerateImplementationPlansDeterministically;
    private import SysengUC02::GenerateAnImplementationPlan;

    requirement <'R-UC02-01'> generateImplementationPlanFromSelectedScenarios {
        doc /* Syseng shall generate a plan when the requested revision,
               scenario selections and nonempty configured rule set resolve,
               the prerequisites are acyclic, and Syseng can determine the
               prerequisite order and an observable outcome for every task.
               Plan return is subject to successful saving under R-UC02-10.
               Syseng shall use the requested repository model revision and
               only planning rules configured by the human engineer.
               Planning shall work before model elements have links to code.

               If Syseng cannot resolve the requested revision, it shall
               identify it in the response and close the request without a
               plan. If a model gap prevents Syseng from determining the
               prerequisite order or an observable outcome for any task,
               Syseng shall return the blocking gaps and current request ID
               and close the request without a plan. In either case,
               planning after correction requires a new request. */
        subject system : Syseng;

        in attribute planningCallReceived : Boolean {
            doc /* An initial planning call was submitted or the original
                   caller submitted a valid continuation under an open ID.
                   This is established from the submission and prior
                   request state. */
        }
        in attribute requestedRevisionResolved : Boolean;
        in attribute hasUnresolvedScenarioSelection : Boolean;
        in attribute hasConfiguredPlanningRules : Boolean;
        in attribute configuredPlanningRulesResolved : Boolean {
            doc /* The complete configured rule set for this call resolved. */
        }
        in attribute hasPrerequisiteCycle : Boolean;
        in attribute hasBlockingModelGap : Boolean {
            doc /* A model gap prevents determining the prerequisite order
                   or an observable outcome for a task. */
        }
        in attribute reportedFailureAndClosedRequest : Boolean;
        in attribute blockingGapReplyIncludesCurrentRequestId : Boolean;
        in attribute planGenerated : Boolean {
            doc /* A generated plan is available for this call and its
                   active request inputs. */
        }
        in attribute planReturnedToCaller : Boolean;
        in attribute planUsesRepositoryRevisionAndRules : Boolean {
            doc /* The generated plan, including one withheld after a failed
                   save, uses the requested model revision and the human
                   engineer's resolved rule configuration. */
        }

        attribute planningInputsResolved : Boolean = planningCallReceived and
            requestedRevisionResolved and not hasUnresolvedScenarioSelection and
            hasConfiguredPlanningRules and configuredPlanningRulesResolved;

        attribute blockingGapReached : Boolean = planningInputsResolved and
            not hasPrerequisiteCycle and hasBlockingModelGap;

        require constraint planGeneratedOnlyForPlannableCalls {
            if planningInputsResolved and not hasPrerequisiteCycle and not hasBlockingModelGap ?
                planGenerated and planUsesRepositoryRevisionAndRules
            else not planGenerated and not planReturnedToCaller
        }

        require constraint blockingFailuresCloseRequest {
            not ((planningCallReceived and not requestedRevisionResolved) or blockingGapReached) or
                reportedFailureAndClosedRequest
        }

        require constraint blockingGapIdentifiesRequest {
            not blockingGapReached or blockingGapReplyIncludesCurrentRequestId
        }
    }

    requirement <'R-UC02-02'> respondToAgentPlanningCalls {
        doc /* Syseng shall accept planning calls from the AI agent or the
               human engineer. The caller selects one or more scenarios
               from a SysML v2 repository model revision. Syseng shall
               provide planning output only in the response to the caller. */
        subject system : Syseng;

        in attribute sentOutputOutsideCallerResponse : Boolean {
            doc /* Syseng sent planning output outside the response to its
                   corresponding call or to someone other than the caller. */
        }

        require constraint planningOutputOnlyInCallerResponse {
            not sentOutputOutsideCallerResponse
        }
    }

    requirement <'R-UC02-03'> handleUnresolvedScenarioSelections {
        doc /* If any scenario selection remains unresolved after the
               requested revision resolves, Syseng shall identify each
               unresolved selection in the response, return the current
               request ID and keep the request open. Syseng shall apply
               corrections submitted under that ID to the same revision
               and retain all previously valid selections. */
        subject system : Syseng;

        in attribute planningCallReceived : Boolean;
        in attribute requestedRevisionResolved : Boolean;
        in attribute hasUnresolvedScenarioSelection : Boolean;
        in attribute reportedUnresolvedSelectionsToCaller : Boolean {
            doc /* The response identifies each selection Syseng could not
                   resolve in the submitted revision. */
        }
        in attribute selectionReplyIncludesCurrentIdAndKeepsRequestOpen : Boolean;
        in attribute selectionCorrectionSubmittedUnderOpenId : Boolean {
            doc /* The original caller submitted corrections under the
                   still-open request ID after a selection blocker. */
        }
        in attribute correctionAppliedToOriginalRevisionWithValidSelectionsRetained : Boolean {
            doc /* The request continued under its original ID and model
                   revision, with the submitted corrections applied and
                   all previously valid selections retained. */
        }

        attribute selectionBlockerReached : Boolean = planningCallReceived and
            requestedRevisionResolved and hasUnresolvedScenarioSelection;

        require constraint unresolvedSelectionsReportedOnCall {
            reportedUnresolvedSelectionsToCaller == selectionBlockerReached
        }

        require constraint unresolvedSelectionsKeepRequestOpen {
            not selectionBlockerReached or selectionReplyIncludesCurrentIdAndKeepsRequestOpen
        }

        require constraint selectionCorrectionsContinueOriginalRequest {
            not selectionCorrectionSubmittedUnderOpenId or
                correctionAppliedToOriginalRevisionWithValidSelectionsRetained
        }
    }

    requirement <'R-UC02-04'> reportUnresolvedPlanningRules {
        doc /* After resolving the requested revision and scenario
               selections, Syseng shall recommend configuring rules if
               none are configured. If rules are configured but cannot
               be resolved, it shall report the rule resolution blocker.
               In both cases Syseng shall withhold the plan, return the
               current request ID and keep the request open for retry.
               On retry under that ID, Syseng shall retain the model
               revision and valid selections and use the human engineer's
               current rule configuration. */
        subject system : Syseng;

        in attribute planningCallReceived : Boolean;
        in attribute requestedRevisionResolved : Boolean;
        in attribute hasUnresolvedScenarioSelection : Boolean;
        in attribute hasConfiguredPlanningRules : Boolean {
            doc /* The human engineer has configured at least one planning rule. */
        }
        in attribute recommendedConfiguringPlanningRules : Boolean {
            doc /* The response recommends that the human engineer configure
                   planning rules. */
        }
        in attribute configuredPlanningRulesResolved : Boolean;
        in attribute ruleResolutionBlockerReported : Boolean {
            doc /* The response identifies what prevented resolution of
                   the configured planning rule set. */
        }
        in attribute planReturnedToCaller : Boolean;
        in attribute currentRequestIdReturnedAndRequestKeptOpen : Boolean {
            doc /* The response carries the ID of the active request and
                   that request remains open for retry. */
        }
        in attribute eligibleRuleRetrySubmitted : Boolean {
            doc /* After the rule blocker cleared, the original caller
                   submitted a retry under the still-open request ID. */
        }
        in attribute retryUsesOriginalRevisionSelectionsAndCurrentRules : Boolean {
            doc /* Syseng accepted the retry under the original ID, kept
                   the original model revision and all valid selections,
                   and used the current rule configuration. */
        }

        attribute readyToResolveRules : Boolean = planningCallReceived and
            requestedRevisionResolved and not hasUnresolvedScenarioSelection;

        attribute rulesMissing : Boolean = readyToResolveRules and not hasConfiguredPlanningRules;
        attribute rulesUnresolved : Boolean = readyToResolveRules and hasConfiguredPlanningRules and
            not configuredPlanningRulesResolved;

        require constraint recommendConfigurationWhenRulesAreAbsent {
            recommendedConfiguringPlanningRules == rulesMissing
        }

        require constraint unresolvedRulesReportedAsBlocker {
            ruleResolutionBlockerReported == rulesUnresolved
        }

        require constraint ruleBlockersKeepRequestOpen {
            not (rulesMissing or rulesUnresolved) or
                (not planReturnedToCaller and currentRequestIdReturnedAndRequestKeptOpen)
        }

        require constraint ruleRetryUsesCurrentConfiguration {
            not eligibleRuleRetrySubmitted or retryUsesOriginalRevisionSelectionsAndCurrentRules
        }
    }

    requirement <'R-UC02-05'> rejectCyclicPrerequisites {
        doc /* When the revision, scenario selections and nonempty
               configured rule set resolve, Syseng shall check the selected
               scenarios and their prerequisites for a dependency cycle.
               If a cycle exists, Syseng shall identify it in the response
               and close the request. Planning after correction requires
               a new request. */
        subject system : Syseng;

        in attribute planningCallReceived : Boolean;
        in attribute requestedRevisionResolved : Boolean;
        in attribute hasUnresolvedScenarioSelection : Boolean;
        in attribute hasConfiguredPlanningRules : Boolean;
        in attribute configuredPlanningRulesResolved : Boolean;
        in attribute hasPrerequisiteCycle : Boolean {
            doc /* The selected scenarios and their prerequisites contain
                   a dependency cycle after applying the planning rules. */
        }
        in attribute requestRejectedWithCycleReport : Boolean {
            doc /* Syseng identified the cycle in the response to the caller
                   and ended the original request. */
        }

        require constraint prerequisiteCyclesRequireRejection {
            requestRejectedWithCycleReport ==
                (planningCallReceived and requestedRevisionResolved and
                    not hasUnresolvedScenarioSelection and hasConfiguredPlanningRules and
                    configuredPlanningRulesResolved and hasPrerequisiteCycle)
        }
    }

    requirement <'R-UC02-06'> limitPlanToSelectedScenarios {
        doc /* The plan shall cover exactly the valid original and corrected
               scenario selections and their prerequisites. */
        subject system : Syseng;

        in attribute planReturnedToCaller : Boolean;
        in attribute planMatchesRequestedScope : Boolean;

        require constraint planCoversOnlyRequestedWork {
            not planReturnedToCaller or planMatchesRequestedScope
        }
    }

    requirement <'R-UC02-07'> describeScenarioTasks {
        doc /* Each task shall describe its observable outcome. Each
               scenario task shall identify the relevant SysML actions,
               components, interfaces and verification cases where
               available and flag gaps in that information. */
        subject system : Syseng;

        in attribute planReturnedToCaller : Boolean;
        in attribute scenarioTasksDescribeOutcomesAndReferences : Boolean {
            doc /* All tasks state observable outcomes, and scenario tasks
                   include available references and flag missing ones. */
        }

        require constraint scenarioTaskDetailsPresent {
            not planReturnedToCaller or scenarioTasksDescribeOutcomesAndReferences
        }
    }

    requirement <'R-UC02-08'> orderPlanByPrerequisites {
        doc /* The plan shall show shared interfaces as prerequisites for
               the tasks that depend on them. Prerequisites shall appear
               before their dependent tasks in the plan. */
        subject system : Syseng;

        in attribute planReturnedToCaller : Boolean;
        in attribute planReflectsPrerequisitesAndOrder : Boolean;

        require constraint prerequisitesPrecedeDependentTasks {
            not planReturnedToCaller or planReflectsPrerequisitesAndOrder
        }
    }

    requirement <'R-UC02-09'> produceDeterministicPlan {
        doc /* Calls with the same model revision, set of resolved scenarios
               and set of resolved planning rules shall yield plans with
               the same tasks, references, dependencies, gap notes and
               presented task order, regardless of scenario submission
               order. Syseng shall use a consistent tie-break for independent
               tasks. Each new request shall have its own ID. */
        subject system : Syseng;

        in attribute planReturnedToCaller : Boolean;
        in attribute earlierComparablePlanReturned : Boolean {
            doc /* An earlier call returned a plan for the same revision,
                   resolved scenario set and resolved rule set, regardless
                   of the scenario submission order. */
        }
        in attribute repeatPlanMatches : Boolean;
        in attribute newPlanningRequestSubmitted : Boolean;
        in attribute distinctRequestIdAssigned : Boolean {
            doc /* The new request received an ID distinct from IDs
                   assigned to other requests. */
        }

        require constraint repeatPlanMatchesOriginal {
            not (planReturnedToCaller and earlierComparablePlanReturned) or repeatPlanMatches
        }

        require constraint newPlanningRequestsUseDistinctIds {
            not newPlanningRequestSubmitted or distinctRequestIdAssigned
        }
    }

    requirement <'R-UC02-10'> saveCompletedRequestAndPlan {
        doc /* After generating a plan, Syseng shall attempt to save the
               completed request and plan under the request ID before
               returning that saved plan and request ID. If saving fails,
               it shall withhold the plan, report the blocker and current
               request ID, and keep that request open. The caller can
               retry under the same ID once the save blocker is resolved. */
        subject system : Syseng;

        in attribute planGenerated : Boolean;
        in attribute saveAttempted : Boolean {
            doc /* Syseng attempted to save a completed request and its
                   generated plan while handling this call. */
        }
        in attribute saveAttemptTargetsGeneratedPlanAfterGeneration : Boolean {
            doc /* The save attempt followed generation and targeted the
                   generated plan and completed record for the same request. */
        }
        in attribute planReturnedToCaller : Boolean;
        in attribute requestAndPlanSavedBeforeResponse : Boolean {
            doc /* Before responding to this call, Syseng successfully
                   saved the completed request and its generated plan under
                   the active request ID. */
        }
        in attribute planReplyMatchesSavedPlanAndCurrentRequestId : Boolean {
            doc /* The returned plan matches the successfully saved plan
                   for the current request and the response carries that ID. */
        }
        in attribute saveFailureReportedWithCurrentIdAndRequestKeptOpen : Boolean {
            doc /* The response identifies the save blocker and includes
                   the active request ID, which remains open for retry. */
        }
        in attribute eligibleSaveRetrySubmitted : Boolean {
            doc /* After the save blocker cleared, the original caller
                   submitted a retry under the still-open request ID. */
        }
        in attribute retryContinuedOriginalRequest : Boolean {
            doc /* Syseng accepted the failed-save retry under its original
                   ID with the same model revision and all valid selections. */
        }

        require constraint generatedPlanRequiresSaveAttempt {
            saveAttempted == planGenerated
        }

        require constraint saveFollowsGenerationForSameRequest {
            not saveAttempted or saveAttemptTargetsGeneratedPlanAfterGeneration
        }

        require constraint successfulSaveRequiresAttempt {
            not requestAndPlanSavedBeforeResponse or saveAttempted
        }

        require constraint requestAndPlanSavedBeforePlanReturn {
            planReturnedToCaller == (planGenerated and requestAndPlanSavedBeforeResponse)
        }

        require constraint returnedPlanIncludesCurrentRequestId {
            not planReturnedToCaller or planReplyMatchesSavedPlanAndCurrentRequestId
        }

        require constraint failedSaveKeepsRequestOpen {
            not (planGenerated and saveAttempted and not requestAndPlanSavedBeforeResponse) or
                saveFailureReportedWithCurrentIdAndRequestKeptOpen
        }

        require constraint saveRetryUsesOriginalRequest {
            not eligibleSaveRetrySubmitted or retryContinuedOriginalRequest
        }
    }

    requirement <'R-UC02-11'> closeRequestAfterReturningPlan {
        doc /* Syseng shall close the request after returning the plan. */
        subject system : Syseng;

        in attribute planReturnedToCaller : Boolean;
        in attribute requestClosedAfterPlanReturn : Boolean {
            doc /* Syseng closed the request after returning its plan.
                   Another plan requires a new request. */
        }

        require constraint planReturnClosesRequest {
            not planReturnedToCaller or requestClosedAfterPlanReturn
        }
    }

    dependency deterministicPlanningNeed from generateImplementationPlanFromSelectedScenarios,
        produceDeterministicPlan
        to GenerateImplementationPlansDeterministically;
    dependency implementationPlanningUseCase from generateImplementationPlanFromSelectedScenarios,
        respondToAgentPlanningCalls, handleUnresolvedScenarioSelections, reportUnresolvedPlanningRules,
        rejectCyclicPrerequisites, limitPlanToSelectedScenarios, describeScenarioTasks,
        orderPlanByPrerequisites, produceDeterministicPlan, saveCompletedRequestAndPlan,
        closeRequestAfterReturningPlan
        to GenerateAnImplementationPlan;
}
