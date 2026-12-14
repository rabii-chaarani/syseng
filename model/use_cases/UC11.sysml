package SysengUC11 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::AIAgent;
    private import SysengNeeds::IdentifyTestsToUpdateAndRun;

    use case def <UC11> IdentifyTestsForChangedFiles {
        doc /* After a code change, the AI agent submits the changed file
               paths, including any removed paths, and identifies the
               repository state for the change.
               Syseng identifies the tests that need updating and the tests
               to run to verify the change. It shows how the identified
               tests relate to the changed files or behaviour.

               If Syseng cannot resolve a changed path or lacks enough
               evidence to determine which tests to update or run, it reports
               the gap, marks the affected selection as incomplete and
               returns the selections it can establish. The agent can
               clarify the input and submit a new request. */
        subject system : Syseng;
        actor agent : AIAgent;

        objective {
            doc /* Give the AI agent the tests to update and the tests to
                   run for the changed files. */
        }
    }

    dependency changedFileTestSelectionNeed from IdentifyTestsForChangedFiles
        to IdentifyTestsToUpdateAndRun;
}
