package firstneeds

// Only a prior independently signed admission can advance to the private
// steps of that same invocation. Revocation is terminal for the launch.
func (s *LaunchSigner) allow(q Request) bool {
	if q.Purpose == "admit" {
		token := "attempt:" + q.Interview.AdmittedAttemptId
		if s.used[token] {
			return false
		}
		s.used[token] = true
		s.used[admissionRef(q)] = true
		return true
	}
	if q.Purpose == "revoke" {
		s.revoked = true
		return true
	}
	if !s.used[admissionRef(q)] {
		return false
	}
	switch q.Purpose {
	case "reserve":
		if s.reserved || q.Reference == "" {
			return false
		}
		s.reserved = true

	case "preflight", "create", "current", "recover", "inspect":
	default:
		return false
	}
	return true
}
