//go:build cgo

package firstneeds

import (
	"fmt"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (m *MachEndpoint) evidence(q Request, image string) bc.UC01ManagedMessageEvidence {
	p, s, r := m.wire.pin, m.spec, m.role
	life := fmt.Sprintf("%d/%d", p.PID, m.wire.stamp)
	key := Digest(r.Public)
	daemon := bc.UC01ManagedDaemonIdentity{ServiceId: "syseng.firstneeds", InstallationGeneration: s.Installation, ExecutableIdentity: image, InstanceId: fmt.Sprintf("%d/%s", os.Getpid(), m.manifest), EndpointIdentity: p.Service, ProcessId: int64(os.Getpid()), EffectiveUserId: int64(os.Geteuid())}
	e := bc.UC01ManagedChannelEnrollment{Daemon: daemon, Caller: s.Caller, ProfileId: s.Profile, SessionId: m.manifest, EnrollmentRevision: m.manifest, Channel: r.Channel, PeerProcessId: r.PID, PeerEffectiveUserId: int64(p.UID), PeerLifetimeIdentity: life, RoleArtifactIdentity: p.Hash, PeerRequirementIdentity: "cdhash:" + p.Hash, ConnectionIdentity: m.connection}
	g := bc.UC01ManagedLaunchGrant{InstallationGeneration: s.Installation, DeploymentControllerIdentity: m.controller, LaunchHandoffIdentity: key, ConsumedLaunchGrantId: m.connection, Caller: s.Caller, ProfileId: s.Profile, SessionId: m.manifest, Channel: r.Channel}
	proof := bc.UC01ManagedInboundLaunchProof{Enrollment: bc.UC01ManagedLaunchEnrollment{ConsumedGrant: g, RegistrationIdentity: key, RoleArtifactIdentity: p.Hash, ProcessLifetimeIdentity: life, PublicVerificationKeyId: key}}
	msg := bc.UC01ManagedLaneMessage{AcceptedSessionIdentity: m.connection, SenderLifetimeIdentity: life, SenderRoleArtifactIdentity: p.Hash}
	return bc.UC01ManagedMessageEvidence{Enrollment: e, LaunchProof: proof, Received: msg, AdmittedExchange: q.Exchange, Operation: "syseng_design", AttemptId: q.Interview.AdmittedAttemptId, CanonicalRequestFingerprint: q.Interview.InterviewFingerprint}
}
