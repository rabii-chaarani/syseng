package firstneeds

import "slices"

func (s *LaunchSigner) matches(c Challenge) bool {
	q := c.Request
	if s.revoked || slices.Contains([]string{s.manifest, c.Nonce}, "") || c.Manifest != s.manifest || c.Channel != s.channel || s.installation != c.Installation {
		return false
	}
	if q.Interview.Caller != s.caller {
		return false
	}
	if slices.Contains([]string{"renew", "revoke"}, q.Purpose) {
		return q.Reference == s.manifest
	}
	return q.Interview.InterviewFingerprint == s.expected &&
		q.Interview.AdmittedAttemptId != "" && q.Exchange.InvocationId == q.Interview.Exchange.InvocationId
}
