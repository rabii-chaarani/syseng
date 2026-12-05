package SysengUC02Inspect {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::PlanningRevision;
    private import SysengUC02Ordering::OrderTasks;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02Scope::*;
    calc def DescribeTask {
        doc /* Preserve the revision's observable outcome, available references and
               gap notes, with the dependencies of this resolved configuration. */
        in ref source : ImplementationTask;
        in ref graph : PrerequisiteGraph;
        in attribute scenario : Boolean;
        return item described : ImplementationTask = new ImplementationTask(
            sourceElement = source.sourceElement, prerequisites = Dependencies(source.sourceElement, graph.links),
            observableOutcome = source.observableOutcome, actions = source.actions,
            components = source.components, interfaces = source.interfaces,
            verificationCases = source.verificationCases, gapNotes = (source.gapNotes,
                if scenario and source.actions->isEmpty() ? "Missing action reference" else (),
                if scenario and source.components->isEmpty() ? "Missing component reference" else (),
                if scenario and source.interfaces->isEmpty() ? "Missing interface reference" else (),
                if scenario and source.verificationCases->isEmpty() ? "Missing verification reference" else ()));
    }

    calc def BlockingGaps {
        doc /* Report the affected task and each reason it cannot be planned. */
        in ref graph : PrerequisiteGraph;
        in ref revision : PlanningRevision;
        attribute unorderedKeys : String[*] = graph.elementNames->select {
            in key : String; revision.indeterminateOrderFor->includes(key)
        };
        attribute missingOutcomes : String[*] = graph.elementNames->select {
            in key : String; not revision.tasksByIdentity->exists { in task : ImplementationTask;
                task.sourceElement == key and task.observableOutcome->notEmpty() and task.observableOutcome != ""
            }
        };
        return attribute gaps : String[*] = (
            unorderedKeys->collect { in key : String; key + " has indeterminate prerequisite order" },
            missingOutcomes->collect { in key : String; key + " lacks an observable outcome" });
    }

    action def InspectScope {
        doc /* Establish a usable order for the selected tasks or report
               the gaps that prevent planning. */
        in item revision : PlanningRevision;
        in item replyRecord : PlanningCallResult;
        in attribute selections : String[*];
        in item resolvedRules : ResolvedPlanningRule[*];
        out item tasks : ImplementationTask[*] ordered = ();
        action collectPrerequisites {
            doc /* Collect exactly the selected scenarios and their transitive
                   declared and resolved-rule prerequisites, including shared
                   interfaces required by dependent tasks. */
            in item rules : ResolvedPlanningRule[*] = resolvedRules;
            item links : PrerequisiteLink[*] = (revision.declaredLinks, rules.prerequisiteLinks);
            attribute reachable : String[*] = Reach(selections, links, ());
            out item closure : PrerequisiteGraph = new PrerequisiteGraph(elementNames = reachable,
                links = links->select { in edge : PrerequisiteLink; reachable->includes(edge.dependent) });
        }
        action assessGaps {
            in item graph : PrerequisiteGraph = collectPrerequisites.closure;
            doc /* Check the model for missing ordering evidence and task outcomes.
                   When both are available, determine a prerequisite order for
                   the full task set. Flag nonblocking reference gaps in the
                   task descriptions. */
            attribute evidenceGaps : String[*] = BlockingGaps(graph, revision);
            item tasksByIdentity : ImplementationTask[*] ordered = revision.tasksByIdentity->select {
                in task : ImplementationTask; graph.elementNames->includes(task.sourceElement)
            }->collect { in task : ImplementationTask;
                DescribeTask(task, graph, revision.scenarioNames->includes(task.sourceElement))
            };
            out item orderedTasks : ImplementationTask[*] ordered =
                if evidenceGaps->isEmpty() ? OrderTasks(tasksByIdentity, ()) else ();
            out attribute blockingGaps : String[*] =
                if evidenceGaps->notEmpty() ? evidenceGaps else
                    if orderedTasks->size() != tasksByIdentity->size()
                    ? "Cannot determine a valid prerequisite order for the selected tasks" else ();
        }
        action replyBlockingGaps {
            doc /* Return all blocking gaps and the ID without a plan. */
            assign replyRecord.outcome := "blockingModelGap";
            assign replyRecord.details := assessGaps.blockingGaps;
        }
        first start then collectPrerequisites;
        succession first collectPrerequisites then assessGaps;
        succession first assessGaps then gapRoute;
        decide gapRoute;
        if assessGaps.blockingGaps->notEmpty() then replyBlockingGaps;
        else acceptScope;
        succession first replyBlockingGaps then closeRequest;
        action closeRequest {
            doc /* Close the active request following the failure reply. */
            assign replyRecord.record.closed := true;
        }
        then done;
        action acceptScope { assign tasks := assessGaps.orderedTasks; } then done;
    }
}
