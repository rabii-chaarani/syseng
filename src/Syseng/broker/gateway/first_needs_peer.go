package gateway

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func boundPeer(e bc.UC01ManagedChannelEnrollment, m bc.UC01ManagedLaneMessage) bool {
	d := e.Daemon
	required := []string{e.ConnectionIdentity, e.PeerLifetimeIdentity, e.RoleArtifactIdentity, e.EnrollmentRevision, e.SessionId, e.PeerRequirementIdentity,
		d.ServiceId, d.InstallationGeneration, d.ExecutableIdentity, d.InstanceId, d.EndpointIdentity, m.MessageIdentity, m.CanonicalLaneMessageDigest}
	return !slices.Contains(required, "") && e.PeerProcessId > 0 && d.ProcessId > 0 && d.EffectiveUserId != e.PeerEffectiveUserId &&
		m.AcceptedSessionIdentity == e.ConnectionIdentity && m.SenderLifetimeIdentity == e.PeerLifetimeIdentity && m.SenderRoleArtifactIdentity == e.RoleArtifactIdentity
}
