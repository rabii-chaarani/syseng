package SysengUC08 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::HumanEngineer;
    private import SysengNeeds::TestTheModel;

    use case def <UC08> ExerciseAnExistingModelScenario {
        doc /* The engineer selects a scenario in an existing SysML v2
               model and supplies any inputs needed for the exercise.
               Syseng runs the scenario as a standalone task and returns
               its observed action order, state changes and outputs where
               those observations are defined by the model.

               If the model is unreadable, the scenario cannot be resolved,
               or a needed input or behaviour is missing, Syseng reports
               the blocker. If execution stops before completing the
               scenario, Syseng reports the failure and returns the
               observations available up to that point. */
        subject system : Syseng;
        actor engineer : HumanEngineer;

        objective {
            doc /* Let the engineer observe how a selected scenario behaves
                   under the supplied inputs, independently of design or
                   change approval. */
        }
    }

    dependency modelExerciseNeed from ExerciseAnExistingModelScenario to TestTheModel;
}
