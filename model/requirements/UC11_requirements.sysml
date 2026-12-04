package SysengUC11Requirements {
    doc /* UC11 verification plan. The method for each requirement is test.

           R-UC11-01. Submit the same changed paths for two repository
           states with distinct expected selections. Include tests with
           evidence for both actions, an update only, a run only and no
           action. Compare each list with expectations derived independently
           from the fixture. Pass if both lists have exactly the expected
           members and each selection has the applicable changed file or
           behaviour as its basis.

           R-UC11-02. Exercise an unresolved path and, in separate runs,
           insufficient update evidence and insufficient run evidence for
           a resolved path. Include established selections and a resolved
           path with no applicable tests. Pass if the response identifies
           each unresolved path or specific evidence gap and affected list,
           retains the established test actions and their supporting basis,
           and makes clear which empty results are established. Retry with
           clarified input whose expected selections differ and check the
           new result. */

    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC11::IdentifyTestsForChangedFiles;

    requirement <'R-UC11-01'> returnTestSelectionsForSubmittedChange {
        doc /* Syseng shall use the repository state and changed paths
               submitted for each request. It shall return the tests to
               update and the tests to run that it can establish, identifying
               which action applies to each test and the changed file or
               behaviour that supports that action. A test may have both
               actions when the evidence supports both. */
        subject system : Syseng;

        in attribute usedSubmittedRepositoryStateAndPaths : Boolean;
        in attribute returnedTestActionsMatchEvidence : Boolean;
        in attribute selectionBasisReportedForEachTestAction : Boolean;

        require constraint testSelectionsUseSubmittedScope {
            usedSubmittedRepositoryStateAndPaths and returnedTestActionsMatchEvidence and
                selectionBasisReportedForEachTestAction
        }
    }

    requirement <'R-UC11-02'> reportTestSelectionGaps {
        doc /* When a changed path cannot be resolved or the evidence is
               insufficient for an update or run selection, Syseng shall
               identify the unresolved path or evidence gap, indicate which
               test selection is incomplete and return any selections it
               can establish. */
        subject system : Syseng;

        in attribute testSelectionGapExists : Boolean {
            doc /* A changed path is unresolved or available evidence is
                   insufficient for a test update or run selection. */
        }
        in attribute gapsAndIncompleteSelectionsIdentified : Boolean;
        in attribute establishedSelectionsAndBasesRetained : Boolean {
            doc /* The result retains every established test action and
                   its supporting changed file or behaviour. */
        }

        assume constraint selectionCannotBeFullyEstablished {
            testSelectionGapExists
        }

        require constraint testSelectionUncertaintyReported {
            gapsAndIncompleteSelectionsIdentified and establishedSelectionsAndBasesRetained
        }
    }

    dependency testSelectionUseCase from returnTestSelectionsForSubmittedChange,
        reportTestSelectionGaps to IdentifyTestsForChangedFiles;
}
