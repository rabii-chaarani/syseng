package SysengUC08WorkflowTraces {
    private import SysengSystem::Syseng;
    private import SysengUC08::ExerciseAnExistingModelScenario;
    private import SysengUC08Workflow::ExerciseScenarioWorkflow;

    part syseng : Syseng { perform action exercise : ExerciseScenarioWorkflow; }
    dependency exerciseUseCase from ExerciseScenarioWorkflow to ExerciseAnExistingModelScenario;
}
