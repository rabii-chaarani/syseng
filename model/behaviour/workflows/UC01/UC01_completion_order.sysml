package SysengUC01CompletionOrder {
    private import ScalarValues::*;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01ProjectReview::*;

    enum def CompletionStep {
        doc /* Work permitted next on the current assembly. */
        enum blocked;
        enum fixTerms;
        enum reviewScenarios;
        enum recordScenarios;
        enum simulate;
        enum reviewFinal;
        enum recordFinal;
    }

    calc def NextCompletionStep {
        doc /* Design Control supplies results only for the current project,
               policy, assembly, terms and execution attempt. The assembly
               outcome includes all ordinary decisions and current checks.
               Terms are accepted only for a nonempty selection with inputs
               and independent expectations fixed before execution. A human
               route requires AllSelectedAgreed. An automatic route requires
               a durable automatic record for every selected scenario.
               A missing or failed attempt never counts as a passing run. */
        in attribute scenarioRoute : DecisionRoute;
        in attribute finalRoute : DecisionRoute;
        in attribute assembly : UC01Outcome;
        in attribute terms : UC01Outcome;
        in attribute humanAgreementsCurrent : Boolean;
        in attribute automaticRecordsCurrent : Boolean;
        in attribute runs : UC01Outcome;
        in attribute finalChecks : UC01Outcome;
        return attribute next : CompletionStep =
            if scenarioRoute == DecisionRoute::blocked or assembly != UC01Outcome::accepted ?
                CompletionStep::blocked else
            if terms == UC01Outcome::notRequested and runs == UC01Outcome::notRequested ?
                CompletionStep::fixTerms else
            if terms != UC01Outcome::accepted ? CompletionStep::blocked else
            if scenarioRoute == DecisionRoute::humanReview and not humanAgreementsCurrent ?
                (if runs == UC01Outcome::notRequested ? CompletionStep::reviewScenarios else CompletionStep::blocked) else
            if scenarioRoute == DecisionRoute::automatic and not automaticRecordsCurrent ?
                (if runs == UC01Outcome::notRequested ? CompletionStep::recordScenarios else CompletionStep::blocked) else
            if runs == UC01Outcome::notRequested ? CompletionStep::simulate else
            if runs != UC01Outcome::accepted or finalChecks != UC01Outcome::accepted or
                finalRoute == DecisionRoute::blocked ? CompletionStep::blocked else
            if finalRoute == DecisionRoute::humanReview ? CompletionStep::reviewFinal
            else CompletionStep::recordFinal;
    }

    dependency routeSource from NextCompletionStep to SysengUC01ProjectReview::RouteDecision;
    dependency protectedTerms from NextCompletionStep to SysengUC01StandaloneAgreement::AllSelectedAgreed;
    dependency execution from NextCompletionStep to SysengUC01SimulationBatch::ExecuteAgreedScenarios;
    dependency outcomes from NextCompletionStep to SysengUC01Verification::VerifySimulationTiming,
        SysengUC01Verification::VerifyCompletionConditions;
}
