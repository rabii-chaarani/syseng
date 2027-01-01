package SysengUC09 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::HumanEngineer;
    private import SysengNeeds::TraceFunctionsToTheModel;

    use case def <UC09> TraceAFunctionOrModelAction {
        doc /* The engineer opens a model from UC01 or UC14 in the workspace.
               The Architecture view shows components, ports, interfaces and
               connections. The Behaviour view shows workflows and state
               machines. Selecting an element reveals its relationships in
               either direction, including the corresponding elements in the
               other view. Following a link keeps the same model revision.
               Missing links remain visible. The engineer can follow a need
               through use cases, requirements, design and verification to
               observed results. Where code exists, the engineer selects
               an implementation function or a model
               action participating in the realisation of modelled behaviour.
               Syseng resolves the selection and presents the corresponding
               model actions for a function or the corresponding
               implementation functions for an action.

               If the selection cannot be resolved, Syseng reports which
               selection needs clarification. If no correspondence can be
               established, Syseng reports the gap and indicates when the
               selected item falls outside the trace scope, where known.
               Syseng distinguishes a design with no implementation yet
               from missing or stale evidence for the selected revision. */
        subject system : Syseng;
        actor engineer : HumanEngineer;

        objective {
            doc /* Let the engineer navigate from either side of a trace
                   between implemented model actions and the functions
                   that realise them. */
        }
    }

    dependency implementationTraceNeed from TraceAFunctionOrModelAction
        to TraceFunctionsToTheModel;
}
