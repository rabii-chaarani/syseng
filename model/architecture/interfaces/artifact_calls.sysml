package SysengArtifactInterfaces {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengUC03Structure::*;
    private import SysengUC04Workflow::RepositoryScaffold;
    private import SysengUC05Evidence::GenerationReply;

    item def GenerateComponentStructure :> AgentCall {
        doc /* Selects a component in a pinned model and states whether the
               result is for initial setup or comparison. */
        item model : ModelSelection;
        attribute selection : String[0..1];
        attribute intendedUse : StructureUse;
    }

    item def ComponentStructureReply :> WorkflowReply {
        doc /* Returns all five supported categories or one failure report.
               The operation only reads the working model and repository. */
        item structure : ComponentStructure[0..1];
        item failure : GenerationFailure[0..1];
    }

    item def GenerateScaffold :> AgentCall {
        doc /* Selects the model from which to derive directory placements. */
        item model : ModelSelection;
    }

    item def ScaffoldReply :> WorkflowReply {
        doc /* Returns the scaffold, which may be empty, or its blocker.
               Applying the scaffold requires a separate authorized operation. */
        item scaffold : RepositoryScaffold[0..1];
        attribute blocker : String[0..1];
    }

    item def GenerateSource :> AgentCall {
        doc /* Selects the model and target language for source generation. */
        item model : ModelSelection;
        attribute targetLanguage : String;
    }

    item def SourceGenerationReply :> WorkflowReply, GenerationReply {
        doc /* Contains source files, interfaces or stubs at the reported
               returned paths, together with the established gaps and blockers.
               A verified unreadable entry is a model-input blocker. Missing
               verified facts affect the outputs depending on those facts.
               A failed or mismatched authority exchange is a tool fault.
               The staged reply takes its files from the accepted invocation
               outcome. The gateway authorizes publication. Applying returned
               files requires its own authorized operation. */
        item files : SourceFile[*];
    }
}
