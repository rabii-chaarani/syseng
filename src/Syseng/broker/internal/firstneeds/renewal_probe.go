package firstneeds

import api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

func renewalProbe(caller api.AuthenticatedCaller, manifest string) Request {
	q := Request{Purpose: "renew", Reference: manifest}
	q.Interview.Caller = caller
	return q
}

// For a renewal the signer accepts only the canonical liveness probe.
// Extra interview, exchange or effect data must not be signed.
func (s *LaunchSigner) permitMessage(q Request) bool {
	if q.Purpose == "renew" {
		return q == renewalProbe(s.caller, s.manifest)
	}
	return s.allow(q)
}
