package SysengClientPorts {
    private import SysengWorkflowContracts::*;
    private import SysengUC15Interface::*;

    port def McpToolPort {
        doc /* Provider view of MCP tool input and its typed modeled result.
               Tool schemas admit the named operation's caller-owned fields. */
        in item request : AgentCall;
        out item reply : WorkflowReply;
    }

    port def AgentDispatchPort {
        doc /* Provider view of the protected adapter dispatch.
               The broker obtains authority separately from the tool arguments. */
        in item dispatch : AgentDispatch;
        out item reply : WorkflowReply;
    }

    port def EngineerWorkflowPort {
        doc /* Provider view of the engineer's authenticated workflow channel.
               The gateway authorizes this route as engineer work. */
        in item request : EngineerCall;
        out item reply : WorkflowReply;
    }

    port def HostObservationPort {
        doc /* Provider view of the independent tool-attempt observation and
               its correlated report. The host reports an outage using its
               protected prerequisite evidence when the broker is unavailable. */
        in item observed : AgentAttempt;
        out item report : AttemptReport;
    }
}
