package SysengDesktopDeployment {
    private import ScalarValues::String;
    private import SysengUC08NativeExecutionInterface::NativeScenarioExecutionPort;

    enum def BrokerTransport {
        doc /* Protected local IPC used by the broker and its role processes. */
        enum unixDomainSocket;
        enum localNamedPipe;
    }

    enum def WorkerCleanup {
        doc /* Native process tree supervision for cancellation and cleanup. */
        enum processGroup;
        enum jobObject;
    }

    part def UC08ScenarioExecutionProvider {
        doc /* Private native OpenSysML derivative owned by ModelAdapter for
               UC08 scenario execution. Qualify the exact upstream source,
               derivative patch and executable identity independently for
               each supported deployment under its device policy. The
               pinned OpenSysML CLI continues to provide model loading,
               validation and semantic queries.

               The Operation Gateway authorizes the exact prepared effect
               for the admitted invocation. ModelAdapter atomically claims
               and consumes the one-use preparation before launching. A
               retry can reuse proven evidence from that launch. It cannot
               launch a second native run, including after an unknown result.
               The launch
               stays within existing worker confinement and cleanup controls
               and consumes the bound immutable model entry and ordered
               inputs. Deny before any execution effect when authority,
               scope, confinement or provider identity cannot be established.

               The native executor records admission before execution effects.
               One native session supplies ordered typed observations and
               terminal evidence for the invocation. ModelAdapter correlates
               these to the authorized call and qualified provider identity.
               Affirmative refusal before native entry establishes no start.
               Missing or contradictory terminal evidence leaves the outcome
               unknown. */
        port execute : NativeScenarioExecutionPort;
    }

    abstract part def DesktopDeployment {
        doc /* Native deployment of the local Syseng application. Broker
               access authenticates the host and engineer roles separately.
               OS access controls constrain workers independently of their
               process tree supervision.

               The protected deployment administrator uses the operating
               system or managed-device installation authority to enroll
               and revoke the authorized human engineer credential for each
               project. The native broker verifies the administrative
               provenance and current enrollment independently of the agent
               and transported configuration. Only the enrolled engineer
               authorizes the complete immutable UC01 edit-rule set. The
               broker verifies that authorization for the project, current
               enrollment, applicable revision scope, rule identity and
               revision, and exact normalized rule bytes. Startup
               configuration can carry the proof. Authority comes from the
               protected enrollment and the verified engineer proof. */
        attribute buildTarget : String;
        attribute transport : BrokerTransport;
        attribute cleanup : WorkerCleanup;
    }

    part def MacOSAppleSilicon :> DesktopDeployment {
        doc /* Uses a Unix domain socket in a protected directory and
               supervises workers with process groups. Qualify each
               Codex and Claude Code profile on the supported macOS build. */
        attribute :>> buildTarget = "darwin/arm64";
        attribute :>> transport = BrokerTransport::unixDomainSocket;
        attribute :>> cleanup = WorkerCleanup::processGroup;
    }

    part def WindowsX64 :> DesktopDeployment {
        doc /* Uses a named pipe with a restrictive access-control list
               and remote clients disabled. Job Objects supervise workers.
               Qualify each native client profile and its Windows access
               controls before enabling governed agent effects. */
        attribute :>> buildTarget = "windows/amd64";
        attribute :>> transport = BrokerTransport::localNamedPipe;
        attribute :>> cleanup = WorkerCleanup::jobObject;
    }

    dependency supportedScenarioExecutionDeployments from UC08ScenarioExecutionProvider to
        MacOSAppleSilicon, WindowsX64;
}
