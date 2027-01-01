package SysengHostArchitecture {
    private import SysengClientPorts::*;
    private import SysengUC01ReviewInterface::EngineerReviewPort;
    private import SysengUC15Interface::ProtectedPrerequisites;

    part def AgentHostProfile {
        doc /* The Syseng integration on each host applies its effective
               profile to native tools, shell sessions, child agents and
               other integrations.
               Its trusted observer owns independent observations of actual
               attempts and per-attempt reports to the agent. The observer
               uses protected current prerequisite evidence and can explain a
               block while the broker or required tool is unavailable.
               Qualify each host build and profile before enabling governed
               project access. */
        port mcp : ~McpToolPort;
        port observation : ~HostObservationPort;
        ref item prerequisites : ProtectedPrerequisites[0..1];
    }

    part def McpAdapter {
        doc /* The shared stdio adapter runs as a separate process launched
               by the trusted client configuration. It dispatches through a
               protected channel with an authenticated host role. The adapter
               has no independent authority over governed project effects. */
        port client : McpToolPort;
        port broker : ~AgentDispatchPort;
    }

    part def EngineerCli {
        doc /* A human-controlled process records decisions against the
               exact review offer and validated draft. Its separate
               workflow channel submits authorized engineer operations. */
        port broker : ~EngineerReviewPort;
        port workflows : ~EngineerWorkflowPort;
    }

    part def EngineerWorkspace {
        doc /* The same SolidJS and SUID client runs in the system browser
               on Linux, Windows and macOS. A local Go process serves the
               packaged assets on loopback and mediates broker calls. A
               paired session is bound to one project. The broker checks
               engineer authority independently of browser pairing.
               The agent host initiates UC01 through the Syseng MCP server.
               The graphical client displays architecture and behaviour
               for an existing model with linked elements in both views.
               It presents approval presets, revision history, evidence and simulation
               results. It sends project approval selections and exact
               review decisions over the authenticated review channel.
               Workflow requests use the gateway. The workspace cannot
               issue agent calls or write project records directly. */
        port reviews : ~EngineerReviewPort;
        port workflows : ~EngineerWorkflowPort;
    }
}
