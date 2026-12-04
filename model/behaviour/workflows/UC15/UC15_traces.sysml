package SysengUC15WorkflowTraces {
    private import SysengSystem::Syseng;
    private import SysengUC15Workflow::EnforceOperationWorkflow;
    private import SysengUC15::EnforceRequiredToolsAndWorkflow;

    part syseng : Syseng { perform action enforce : EnforceOperationWorkflow; }
    dependency useCaseTrace from EnforceOperationWorkflow to EnforceRequiredToolsAndWorkflow;
}
