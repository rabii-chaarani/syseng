package SysengBrokerArchitecture {
    private import SysengOperationGateway::OperationGateway;
    private import SysengDesignAndPlanning::*;
    private import SysengArtifactGeneration::ArtifactGeneration;
    private import SysengModelReviewAndExecution::ModelReviewAndExecution;
    private import SysengCodeEvidence::CodeEvidence;
    private import SysengProjectServices::*;
    private import SysengClientPorts::*;
    private import SysengUC01ReviewInterface::EngineerReviewPort;
    private import SysengDesktopDeployment::*;

    part def LocalBroker {
        doc /* Owns project state and controls the effects of governed agent
               operations. Each native target has one Go executable for
               the broker, stdio adapter and engineer CLI, which run as
               separately authenticated processes. Host and engineer channels have
               distinct authority even when they share an operating-system
               account. The broker synchronizes controlling policy changes
               from Design Control with the gateway's final effect checks and
               publication. Model, repository and test workers stage outputs
               without project write authority. */

        port codexTools : AgentDispatchPort;
        port claudeCodeTools : AgentDispatchPort;
        port codexObservations : HostObservationPort;
        port claudeCodeObservations : HostObservationPort;
        port engineerDecisions : EngineerReviewPort;
        port engineerWorkflows : EngineerWorkflowPort;

        part gateway : OperationGateway;
        part designControl : DesignControl;
        part planning : Planning;
        part artifactGeneration : ArtifactGeneration;
        part modelReviewAndExecution : ModelReviewAndExecution;
        part codeEvidence : CodeEvidence;
        part projectRecords : ProjectRecords;
        part modelAdapter : ModelAdapter;
        part repositoryAdapter : RepositoryAdapter;
        part testRunner : TestRunner;

        connection codexRequests connect codexTools to gateway.agentTools;
        connection claudeCodeRequests connect claudeCodeTools to gateway.agentTools;
        connection codexAttempts connect codexObservations to gateway.hostObservations;
        connection claudeCodeAttempts connect claudeCodeObservations to gateway.hostObservations;
        connection humanDecisions connect engineerDecisions to designControl.reviews;
        connection engineerRequests connect engineerWorkflows to gateway.engineerWork;
        connection designOperations connect gateway.design to designControl.work;
        connection planningOperations connect gateway.plans to planning.work;
        connection generationOperations connect gateway.generation to artifactGeneration.work;
        connection reviewOperations connect gateway.review to modelReviewAndExecution.work;
        connection evidenceOperations connect gateway.evidence to codeEvidence.work;
        connection governedRecords connect gateway.records to projectRecords.access;
        connection governedModelAccess connect gateway.modelAccess to modelAdapter.access;
        connection governedRepositoryAccess connect gateway.repositoryAccess to repositoryAdapter.access;
        connection governedCheckExecution connect gateway.checks to testRunner.execute;
    }

    dependency supportedDeployments from LocalBroker to MacOSAppleSilicon, WindowsX64, LinuxX64;
}
