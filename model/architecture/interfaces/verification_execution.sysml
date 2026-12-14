package SysengVerificationExecutionInterface {
    private import ScalarValues::String;
    private import SysengUC10Evidence::EndedExecution;
    private import SysengUC10Evidence::VerificationTarget;

    item def RunnerObservation {
        doc /* The isolated runner reports a launch blocker or an observed
               ending with the actual build. Model Review and Execution
               evaluates the verification case criteria. */
        attribute launchCause : String[0..1];
        attribute launchObservations : String[*] ordered nonunique;
        item ended : EndedExecution[0..1];
    }

    port def VerificationExecutionPort {
        doc /* Provider view of one approved linked check. The resolved target
               identifies the case, functions and intended build. The isolated
               runner reports the actual build, observations and termination. */
        in item target : VerificationTarget;
        out item result : RunnerObservation;
    }
}
