package SysengUC02 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GenerateImplementationPlansDeterministically;

    use case def <UC02> GenerateAnImplementationPlan {
        doc /* The human engineer configures the planning rules separately
               from planning calls. The AI agent or human engineer selects
               one or more scenarios from a repository model revision and
               calls Syseng directly for a plan. Syseng assigns a request ID
               and resolves the selections against that revision. Syseng uses
               only the configured planning rules to identify prerequisites.

               If Syseng cannot resolve the model revision, it reports the
               problem and closes the request. The caller starts a new
               request after correcting the problem.

               If Syseng cannot resolve a scenario selection, it returns the
               unresolved selections and the request ID, keeps the request
               open and retains the valid selections. The caller submits
               corrections using the same request ID and model revision.

               If no planning rules are configured, Syseng responds with
               the request ID and a recommendation to configure rules, and
               keeps the request open. An AI agent caller can ask the human
               engineer to configure rules. After the engineer configures
               them, the caller retries using the same request ID and
               model revision.

               If planning rules are configured but Syseng cannot resolve
               them, it withholds the plan, reports the blocker and request
               ID, and keeps the request open. The caller can retry using
               that ID after the rules are corrected.

               With the selections and configured planning rules resolved,
               Syseng checks the prerequisites for a cycle. If it finds a
               cycle, it identifies it in the response and closes the
               request. The caller starts a new request after correction.

               If a model gap prevents Syseng from determining the
               prerequisite order or an observable outcome for any task,
               Syseng returns the request ID and the blocking gaps,
               withholds the plan, and closes the request. After correcting
               the model, the caller starts a new request against the
               corrected model revision.
               Otherwise, Syseng generates the plan and flags any model
               gaps in it.

               If the modelled system has yet to be implemented, Syseng
               uses the repository model at that revision and the configured
               planning rules to plan the initial build of the selected
               scenarios and their prerequisites.

               Syseng saves the completed request and plan under the request
               ID before returning the plan. If saving fails, it withholds
               the plan, reports the blocker and request ID, and keeps the
               request open. The caller can retry using that ID once the
               save blocker is resolved.

               After saving succeeds, Syseng returns the plan and ID to the
               caller and closes the request. Generating another plan
               requires a new request. */

        subject system : Syseng;
        actor agent : AIAgent;
        actor engineer : HumanEngineer;

        objective {
            doc /* A successful call gives the caller a dependency-ordered
                   plan covering the selected scenarios and their
                   prerequisites. The plan shows shared interfaces as
                   prerequisites for the tasks that depend on them. Every
                   task identifies an observable outcome. Each scenario
                   task also identifies the relevant SysML actions,
                   components, interfaces and verification cases where
                   available, and flags gaps in that information.

                   The same model revision, set of resolved scenarios and
                   set of resolved planning rules yield the same tasks,
                   dependencies, gap notes and presented task order,
                   regardless of scenario submission order. Syseng uses a
                   consistent tie-break when independent tasks can appear
                   in either order. Each request has its own ID. Planning
                   can start before links to code exist. */
        }
    }

    dependency implementationPlanningNeed from GenerateAnImplementationPlan
        to GenerateImplementationPlansDeterministically;
}
