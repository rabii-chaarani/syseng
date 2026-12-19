package firstneeds

import "crypto/ed25519"

// Sign only the approved role's domain-separated challenge. A grant that
// might have been spent cannot be restored by restoring local databases.
func (s *LaunchSigner) Respond(c Challenge) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.matches(c) || s.used[c.Nonce] {
		return nil, ErrUnverified
	}
	// Enrollment only proves liveness. It must not create business admission.
	if !s.permitMessage(c.Request) {
		return nil, ErrUnverified
	}
	s.used[c.Nonce] = true
	return ed25519.Sign(s.key, c.Bytes()), nil
}
