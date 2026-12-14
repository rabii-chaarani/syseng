package SysengArtifactGeneration {
    private import SysengUC03Lifecycle::UC03InvocationLifecycle;
    private import SysengUC04Lifecycle::UC04InvocationLifecycle;
    private import SysengUC05Lifecycle::UC05InvocationLifecycle;
    private import SysengWorkflowDispatchInterface::WorkflowDispatchPort;

    part def ArtifactGeneration {
        doc /* Owns component structure, repository scaffold and source
               generation invocations. Returns model-supported artifacts
               and blockers. Applying a returned artifact is a separate
               governed operation. */
        port work : WorkflowDispatchPort;
        part componentStructureInvocation[0..*] {
            exhibit state lifecycle : UC03InvocationLifecycle;
        }
        part repositoryScaffoldInvocation[0..*] {
            exhibit state lifecycle : UC04InvocationLifecycle;
        }
        part sourceGenerationInvocation[0..*] {
            exhibit state lifecycle : UC05InvocationLifecycle;
        }
    }
}
