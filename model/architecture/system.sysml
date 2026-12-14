package SysengSystem {
    private import SysengBrokerArchitecture::LocalBroker;
    private import SysengHostArchitecture::*;

    part def Syseng {
        doc /* The local Go application coordinates design, planning, artifacts,
               review, verification and code evidence for Codex and Claude Code.
               Its broker authorizes agent effects. The engineer records decisions
               through a separate authenticated process. */

        part codexProfile : AgentHostProfile;
        part claudeCodeProfile : AgentHostProfile;
        part codexAdapter : McpAdapter;
        part claudeCodeAdapter : McpAdapter;
        part engineerCli : EngineerCli;
        part broker : LocalBroker;

        connection codexMcp connect codexProfile.mcp to codexAdapter.client;
        connection claudeCodeMcp connect claudeCodeProfile.mcp to claudeCodeAdapter.client;
        connection codexDispatch connect codexAdapter.broker to broker.codexTools;
        connection claudeCodeDispatch connect claudeCodeAdapter.broker to broker.claudeCodeTools;
        connection codexObservation connect codexProfile.observation to broker.codexObservations;
        connection claudeCodeObservation connect claudeCodeProfile.observation to broker.claudeCodeObservations;
        connection engineerReview connect engineerCli.broker to broker.engineerDecisions;
        connection engineerWorkflow connect engineerCli.workflows to broker.engineerWorkflows;
    }
}
