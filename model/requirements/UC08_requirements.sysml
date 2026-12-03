package SysengUC08Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC08::ExerciseAnExistingModelScenario;

    requirement <'R-UC08-01'> executeSelectedModelScenario {
        doc /* When the selected SysML v2 model is readable, the scenario
               resolves and the inputs and behaviour needed to start are
               available, Syseng shall run it with the supplied inputs as
               a standalone exercise. On completion, it shall return
               the observed action order, state changes and outputs where
               defined by the model. */
        subject system : Syseng;

        in attribute scenarioReadyToExercise : Boolean {
            doc /* The selected model is readable, the scenario resolves and
                   the inputs and modelled behaviour needed to start it
                   are available. */
        }
        in attribute exerciseAvailableIndependentlyOfApproval : Boolean;
        in attribute selectedScenarioRunWithSubmittedInputs : Boolean {
            doc /* The exercise ran the scenario selected from the model
                   for this request, using the submitted inputs. */
        }
        in attribute scenarioExecutionCompleted : Boolean;
        in attribute observationsMatchCompletedExecution : Boolean {
            doc /* The reply reflects the action order, state changes and
                   outputs observed in that execution of the selected
                   scenario, where defined by the model. */
        }

        assume constraint applicable {
            scenarioReadyToExercise
        }

        require constraint requiredOutcome {
            exerciseAvailableIndependentlyOfApproval and selectedScenarioRunWithSubmittedInputs and
                (not scenarioExecutionCompleted or observationsMatchCompletedExecution)
        }
    }

    requirement <'R-UC08-02'> reportBlockedScenarioExecution {
        doc /* If Syseng cannot read the model or resolve the selected
               scenario, or if an input or behaviour needed to start it is
               missing, Syseng shall report the specific blocker to the
               engineer before starting execution. */
        subject system : Syseng;

        in attribute scenarioReadyToExercise : Boolean;
        in attribute scenarioExecutionStarted : Boolean;
        in attribute scenarioExecutionBlockerReported : Boolean;

        assume constraint applicable {
            not scenarioReadyToExercise
        }

        require constraint requiredOutcome {
            not scenarioExecutionStarted and scenarioExecutionBlockerReported
        }
    }

    requirement <'R-UC08-03'> reportInterruptedScenarioExecution {
        doc /* If the selected scenario starts and stops before completion,
               including when it encounters missing behaviour, Syseng
               shall report what caused the interruption and return the
               observations available from that execution up to the stop. */
        subject system : Syseng;

        in attribute scenarioExecutionStoppedBeforeCompletion : Boolean;
        in attribute executionFailureReported : Boolean;
        in attribute availableObservationsBeforeStopReturned : Boolean {
            doc /* The reply retains the observations available from the
                   interrupted execution of the selected scenario. */
        }

        assume constraint applicable {
            scenarioExecutionStoppedBeforeCompletion
        }

        require constraint requiredOutcome {
            executionFailureReported and availableObservationsBeforeStopReturned
        }
    }

    dependency approvedUseCase from executeSelectedModelScenario,
        reportBlockedScenarioExecution,
        reportInterruptedScenarioExecution
        to ExerciseAnExistingModelScenario;
}
