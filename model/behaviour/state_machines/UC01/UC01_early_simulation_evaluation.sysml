package SysengUC01EarlySimulationEvaluation {
    private import ScalarValues::String;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01EarlyObservations::SameEarlyTarget;
    private import SysengUC01EarlyObservations::UC01EarlyStart;
    private import SysengUC01EarlyObservations::UC01EarlyTarget;
    private import SysengUC01EarlySimulation::RunRequestedEarlySimulation;
    private import SysengUC01Simulation::UC01SimulationEvidence;

    abstract state def UC01EarlyEvaluation {
        doc /* Bind the Syseng-assigned invocation and its revision and scenario
               selectors before dispatch. Evaluate the retained target once when an event carries that
               occurrence or a fully identified match. The workflow can then reject
               a sparse bound target. Other targets and dispatches after evaluation
               starts have no enabled transition.

               The workflow checks intent, resolves the current retained revision
               and agreed scenario, and rechecks governed admission at simulator
               entry. It retains a verified start before observing the terminal
               result. Only its correlated observations populate this record. */
        ref item target : UC01EarlyTarget;
        attribute outcome : UC01Outcome = UC01Outcome::notRequested;
        attribute reason : String = "";
        ref item started : UC01EarlyStart[0..1];
        ref item earlyEvidence : UC01SimulationEvidence[0..1];

        entry; then awaitingRequest;
        state awaitingRequest;
        state evaluating {
            entry action evaluate {
                first start;
                then action run : RunRequestedEarlySimulation {
                    in item :>> requested = target;
                }
                then action retainOutcome {
                    assign started := run.started;
                    assign earlyEvidence := run.earlyEvidence;
                    assign outcome := run.outcome;
                    assign reason := run.reason;
                }
                then done;
            }
        }
        transition submit first awaitingRequest
            accept request : UC01EarlyTarget
            if request == target or SameEarlyTarget(target, request)
            then evaluating;
    }
}
