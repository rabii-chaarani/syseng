package gateway

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func separateLanes(s bc.UC01ManagedFirstNeedsSession) bool {
	a, b := s.Dispatch.Enrollment, s.Observation.Enrollment
	left, right := a.Daemon, b.Daemon
	if left.EndpointIdentity == right.EndpointIdentity {
		return false
	}
	left.EndpointIdentity = right.EndpointIdentity
	return left == right && a.SessionId == b.SessionId && a.PeerLifetimeIdentity != b.PeerLifetimeIdentity &&
		a.PeerProcessId != b.PeerProcessId && a.ConnectionIdentity != b.ConnectionIdentity &&
		s.Dispatch.LaunchProof.ChallengeConsumptionId != s.Observation.LaunchProof.ChallengeConsumptionId &&
		s.Dispatch.LaunchProof.Enrollment.PublicVerificationKeyId != s.Observation.LaunchProof.Enrollment.PublicVerificationKeyId
}
