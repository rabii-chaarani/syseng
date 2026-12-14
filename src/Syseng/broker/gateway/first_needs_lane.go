package gateway

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Correlate the projections returned by the protected verifier. These
// comparisons cannot authenticate a message or consume a challenge.
func (run *firstRun) lane(q FirstUseRequest, msg bc.UC01ManagedMessageEvidence, channel bc.UC01ManagedChannel) bool {
	e := msg.Enrollment
	if e.Channel != channel || e.Caller != q.Interview.Caller || e.ProfileId != run.authority.attempt.ProfileId {
		return false
	}
	if msg.AdmittedExchange != q.Exchange || msg.Operation != "syseng_design" || msg.AttemptId != q.Interview.AdmittedAttemptId || msg.CanonicalRequestFingerprint != q.Interview.InterviewFingerprint {
		return false
	}
	return boundPeer(e, msg.Received) && boundLaunch(e, msg.LaunchProof)
}
