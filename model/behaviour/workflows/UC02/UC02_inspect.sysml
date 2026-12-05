package SysengUC02Inspect {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::PlanningRevision;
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

    calc def FindCycle {
        doc /* Return a cycle witness only from the selected closure. */
        in ref graph : PrerequisiteGraph;
        attribute roots : String[*] ordered = graph.elementNames->select {
            in key : String; Reach(Dependencies(key, graph.links), graph.links, ())->includes(key)
        };
        return attribute cycle : String[*] ordered nonunique = if roots->isEmpty()
            ? () else CycleFrom(roots#(1), roots#(1), graph.links, ());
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
        doc /* Identify the selected closure and reject cycles before assessing task gaps. */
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
        action checkCycles {
            in item graph : PrerequisiteGraph = collectPrerequisites.closure;
            out attribute cycle : String[*] ordered nonunique = FindCycle(graph);
        }
        action replyCycle {
            doc /* Identify the detected cycle and withhold the plan. */
            assign replyRecord.outcome := "cycle";
            assign replyRecord.details := checkCycles.cycle;
        }
        action assessGaps {
            in item graph : PrerequisiteGraph = collectPrerequisites.closure;
            doc /* Identify every gap preventing prerequisite ordering or determination
                   of an observable outcome for any task. Produce the closure task descriptions,
                   in stable model identity order, with references and nonblocking gap notes.
                   Missing code links allow planning. */
            out attribute blockingGaps : String[*] = BlockingGaps(graph, revision);
            out item tasksByIdentity : ImplementationTask[*] ordered = revision.tasksByIdentity->select {
                in task : ImplementationTask; graph.elementNames->includes(task.sourceElement)
            }->collect { in task : ImplementationTask;
                DescribeTask(task, graph, revision.scenarioNames->includes(task.sourceElement))
            };
        }
        action replyBlockingGaps {
            doc /* Return all blocking gaps and the ID without a plan. */
            assign replyRecord.outcome := "blockingModelGap";
            assign replyRecord.details := assessGaps.blockingGaps;
        }
        first start then collectPrerequisites;
        succession first collectPrerequisites then checkCycles;
        succession first checkCycles then cycleRoute;
        decide cycleRoute;
        if checkCycles.cycle->notEmpty() then replyCycle;
        else assessGaps;
        succession first replyCycle then terminalFailure;
        succession first assessGaps then gapRoute;
        decide gapRoute;
        if assessGaps.blockingGaps->notEmpty() then replyBlockingGaps;
        else acceptScope;
        succession first replyBlockingGaps then terminalFailure;
        merge terminalFailure;
        then action closeRequest {
            doc /* Close the active request following the failure reply. */
            assign replyRecord.record.closed := true;
        }
        then done;
        action acceptScope { assign tasks := assessGaps.tasksByIdentity; } then done;
    }
}
