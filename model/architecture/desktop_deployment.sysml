package SysengDesktopDeployment {
    private import ScalarValues::String;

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

    abstract part def DesktopDeployment {
        doc /* Native deployment of the local Syseng application. Broker
               access authenticates the host and engineer roles separately.
               OS access controls constrain workers independently of their
               process tree supervision. */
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
}
