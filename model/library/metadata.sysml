package SysengPlanningMetadata {
    private import ScalarValues::String;

    metadata def TaskOutcome {
        doc /* States the observable result of completing a non-scenario
               prerequisite task. Attach one outcome to its source element. */
        attribute outcome : String;
    }
}
