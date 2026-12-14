# Managed first-use Mach transport

The trusted launcher supplies a fresh secret per role over a private pipe, the peer PID, effective UID, CodeDirectory hash, and a service name. Only the internal launcher may select these fields. The role keeps its own signing key. Enrollment authenticates the installation and both public keys. The deployment controller must separately protect the launch handoff and the running processes.

Each role sends a fixed authenticated hello. The broker responds with a fixed authenticated hello before sending the first challenge. Packet authentication covers the installation, role, service, direction, type, alternating sequence number and payload. The broker consumes a verified response once for the matching request. Sessions terminate on interruption, authentication failure or a six-second receive timeout. The diagnostic timeout limits this development run. A new launch requires fresh enrollment.

## Native verification

Run on Darwin arm64 with cgo and an active GUI session. The command creates and removes five randomized jobs in the current user's GUI domain. All signing is temporary and ad hoc. The launcher verifies the service PID, process tree and executable paths before releasing enrollment. It checks the persisted stores independently after the denial and verifies removal of each job and both primary role processes.

```sh
SYSENG_TEST_PROJECT_GIT=/absolute/path/to/codebaseGraph/.git python3 -B tests/Syseng/broker/managed/verify_mach.py
```

The Git directory must contain commit 9321292cea1465f13df0dedb8ce00f8c04e05b57. The harness signs three copies of its private test executable with distinct identifiers. A changed expected process, a mismatched incoming code requirement and a changed secret must each fail before provisioning. The successful transport case must reach Gateway preflight and refuse the shared UID.

## Deployment boundary

Ordinary startup never selects this adapter. The development broker also acts as launcher and has no independent authority to attest its own installation. Separate account protection, trusted installation and role authorization, worker confinement, independent recovery and live protected readback remain unqualified. The previous controlled provisioning test exercises the positive path separately. Neither test issues deployment credentials.
