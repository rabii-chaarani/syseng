package SysengModelEvidenceInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengModelTypes::*;
    private import SysengDesignTypes::ModelDiagnostics;
    private import SysengUC08Exercise::*;

    enum def ModelEvidenceOperation {
        doc /* Operations of the pinned model provider. */
        enum load;
        enum validate;
        enum exercise;
    }

    item def ModelEvidenceCall {
        doc /* An authorized model operation at its resolved source scope.
               Draft files and scenario inputs are present when applicable. */
        item scope : EvidenceScope;
        attribute modelEntry : String;
        attribute operation : ModelEvidenceOperation;
        item draft : SourceFile[*] ordered;
        item scenario : ScenarioRequest[0..1];
    }

    item def ModelEvidenceResult {
        doc /* Actual resolved model evidence, diagnostics or run observations
               for the pinned scope and exact draft when applicable. */
        item scope : EvidenceScope;
        attribute draftFingerprint : String[0..1];
        item resolved : ResolvedSysMLModel[0..1];
        item diagnostics : ModelDiagnostics[0..1];
        item observations : RunObservations[0..1];
        attribute blocker : String[0..1];
    }

    port def ModelEvidencePort {
        doc /* Provider view of authorized model loading, checking and exercise. */
        in item request : ModelEvidenceCall;
        out item result : ModelEvidenceResult;
    }
}
