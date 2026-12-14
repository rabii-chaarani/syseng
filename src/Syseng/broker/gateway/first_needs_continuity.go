package gateway

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

// The verifier can recheck an original already-consumed proof, or attest
// a distinct message with its own consumption. Never mix the two modes.
func continuousSession(a, b bc.UC01ManagedFirstNeedsSession) bool {
	if enrollments(a) != enrollments(b) {
		return false
	}
	oldDispatch, newDispatch := messageContinuity(a.Dispatch, b.Dispatch)
	oldObservation, newObservation := messageContinuity(a.Observation, b.Observation)
	return (oldDispatch && oldObservation) || (newDispatch && newObservation)
}

func messageContinuity(a, b bc.UC01ManagedMessageEvidence) (bool, bool) {
	same := a.LaunchProof.ChallengeConsumptionId == b.LaunchProof.ChallengeConsumptionId
	return same && a.Received == b.Received, !same && a.Received.MessageIdentity != b.Received.MessageIdentity
}

type laneIdentity struct {
	channel bc.UC01ManagedChannelEnrollment
	launch  bc.UC01ManagedLaunchEnrollment
}

func enrollments(s bc.UC01ManagedFirstNeedsSession) [2]laneIdentity {
	return [2]laneIdentity{
		{s.Dispatch.Enrollment, s.Dispatch.LaunchProof.Enrollment},
		{s.Observation.Enrollment, s.Observation.LaunchProof.Enrollment},
	}
}
