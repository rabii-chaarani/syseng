package SysengUC08Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC08Requirements::*;

    verification def <'VC-UC08-01'> VerifyStandaloneScenarioExecution {
        doc /* Choose a readable model and a resolvable scenario with all
               inputs and behaviour needed to start. Exercise it as a
               standalone task with two input sets independently expected
               to complete, with distinguishable model-defined action
               orders, state changes and outputs. Observe each actual
               execution independently.

               Use a readable model with a resolvable standalone scenario and
               two inputs whose branches produce different action orders,
               states and output. Derive both traces from the scenario before
               running `syseng exercise` with each input and without an active
               approval. Observe the actual start parameters and trace through
               completion. Compare each ordered reply with the independently
               captured run. The two success controls in
               `check_uc08_workflow.py` exercise reporting of modeled
               observations. */
        subject system : Syseng;

        objective {
            doc /* Pass if each run uses the selected model, scenario and supplied
                   inputs independently of design or change approval, and
                   both runs complete. Each reply matches that run's
                   model-defined action order, state changes and outputs
                   as observed. */
            verify executeSelectedModelScenario;
        }
    }

    verification def <'VC-UC08-02'> VerifyScenarioExecutionStartBlockers {
        doc /* Separately exercise an unreadable model, an unresolved scenario,
               a missing input required at start and missing behaviour
               needed at start. Observe whether scenario execution begins.

               Run the four denied-start cases from `check_uc08_workflow.py`
               with a readable valid control. Vary only unreadable model,
               unresolved scenario, missing input or missing starting behavior
               per call and declare the expected blocker. For a product run,
               monitor the scenario runner as `syseng exercise` handles each
               call. The reply names the applicable blocker and the run has no
               start event. */
        subject system : Syseng;

        objective {
            doc /* Pass if each response identifies the specific blocker to the
                   engineer and scenario execution never starts. */
            verify reportBlockedScenarioExecution;
        }
    }

    verification def <'VC-UC08-03'> VerifyInterruptedScenarioEvidence {
        doc /* Use a selected scenario with all prerequisites needed to start.
               Exercise a branch in which missing behaviour is encountered
               after at least one observable action. Also exercise an execution
               interruption after observable progress. Capture each actual stop
               and its preceding observations independently.

               Run the missing-post-start-behavior and interrupted branches in
               `check_uc08_workflow.py`. Use a product fixture with two
               distinguishable observable steps, then omit behavior required at
               the second step or interrupt after the first. Record the actual
               start, progress, and stop cause and compare them with the reply
               in order. Use a second run with different progress to detect
               misattributed observations. */
        subject system : Syseng;

        objective {
            doc /* Pass if each response identifies what caused the interruption
                   and retains all available observations from that run up to the
                   stop. Observations from a different run fail the comparison. */
            verify reportInterruptedScenarioExecution;
        }
    }
}
