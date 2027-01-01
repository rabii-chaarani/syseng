package SysengDesktopDeployment {
    private import ScalarValues::String;
    private import SysengUC08NativeExecutionInterface::NativeScenarioExecutionPort;

    enum def BrokerTransport {
        doc /* Protected local IPC used by the broker and its role processes. */
        enum unixDomainSocket;
        enum localNamedPipe;
        enum machXpc;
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
               protected enrollment and the verified engineer proof.

               Protected deployment provisioning independently establishes
               first-project identity, default-only order authority and the
               exact registered immutable base for first Needs initialization.
               The native broker owns the protected deployment record of
               first-use reservations and retirement. It keeps that record
               outside the restorable project image, independently of edit
               rules and under the deployment trust boundary. It reserves a
               proof once for the exact project, base and effect before writer
               entry. A reservation remains ineligible for new entry even
               when its Records outcome is absent, unknown or restored. An
               absent or restored project record cannot renew authority. */
        attribute buildTarget : String;
        attribute transport : BrokerTransport;
        attribute cleanup : WorkerCleanup;
    }

    part def MacOSAppleSilicon :> DesktopDeployment {
        doc /* Uses a Unix domain socket in a protected directory and
               supervises workers with process groups. Qualify each
               Codex and Claude Code profile on the supported macOS build.
               The ordinary Codex profile supports standalone design in a
               local session without a registered model, managed daemon or
               protection enrollment. The broker authenticates the engineer
               through a separate human-controlled process on the engineer
               channel. The graphical workspace uses this engineer role.
               Show the exact draft and validation result. At selected
               points require deliberate approval or withholding. Missing
               reviewer identity blocks a human decision or settings change.
               Only the broker can record an automatic decision under the
               current selection. The agent cannot decide.
               Managed first-use initialization is for existing-model edits.
               The ordinary profile does not initialize managed edits. */
        attribute :>> buildTarget = "darwin/arm64";
        attribute :>> transport = BrokerTransport::unixDomainSocket;
        attribute :>> cleanup = WorkerCleanup::processGroup;
    }

    part def MacOSManagedFirstNeeds :> MacOSAppleSilicon {
        doc /* Protected installation runs the existing native broker as a
               managed daemon under a dedicated operating-system identity.
               The managed broker owns its endpoints and enforces authorized
               session enrollment and mutual broker/client identity across
               OS users for existing logical IPC roles. The managed
               dispatch and host observation lanes use Mach XPC and verified
               per-message peer requirements at the listener and both ends
               of each accepted session before activation. Pin distinct
               installed broker, host and adapter role artifacts. Verify the
               independently enrolled live process for the received message
               in addition to its code signature. A process replacement or
               unverifiable message has no managed admission. Caller configuration
               cannot establish either peer identity or select the broker's
               endpoints. Ordinary problem-only opening is provider-free.

               The protected deployment controller owns direct execution
               enrollment and a private, one-use launch handoff to the exact
               installed broker, host and adapter role instances. It
               independently verifies the created process lifetime and pins
               the public verification key for that role. Enforce OS
               isolation of the process-held private key from
               caller and peer processes. Close the enrollment handoff and
               prevent inheritance of credentials or handles into children
               and tool workers. Same-signature replacements do not inherit
               enrollment. The enrolled role has no general signing service
               and uses its key only for its authorized canonical messages.

               The broker owns one authoritative protected reservation store
               outside supported project and broker cache restore images.
               It independently checks the active deployment generation and
               exact first-use proof. Project Records owns the canonical
               Design, schedule, version and original transaction settlement.
               A copy in the project or broker cache grants no reservation
               authority. Loss or restoration of the authority domain
               disables first use until protected deployment independently
               re-establishes current state.

               The deployment confines Go, Git and OpenSysML workers under
               privileges limited to the approved project, repository and
               scratch work. Their execution does not inherit the broker's
               reservation store or protected Records write authority. */
        attribute managedFirstUseTransport : BrokerTransport = BrokerTransport::machXpc {
            doc /* Only the managed dispatch and host-observation lanes use
                   this allocation. The ordinary Unix/MCP deployment and
                   its provider-free opening retain their existing routes.
                   A Unix connection identity cannot authorize this work. */
        }
    }

    part def LinuxX64 :> DesktopDeployment {
        doc /* The workspace uses a protected Unix domain socket for local
               broker communication. Worker processes run in a dedicated
               process group. Qualify access controls and cleanup on Linux
               independently of macOS. */
        attribute :>> buildTarget = "linux/amd64";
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

    dependency workspaceDeployments from SysengHostArchitecture::EngineerWorkspace
        to LinuxX64, WindowsX64, MacOSAppleSilicon;

    dependency supportedScenarioExecutionDeployments from UC08ScenarioExecutionProvider to
        MacOSAppleSilicon, WindowsX64;
}
