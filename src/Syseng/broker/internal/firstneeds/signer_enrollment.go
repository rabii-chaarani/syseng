package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	"os"
)

// Enroll consumes the private handoff only for the signed installation
// that names this process, lane and public key.
func (s *LaunchSigner) Enroll(root ed25519.PublicKey, spec InstallSpec, signature []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.manifest != "" || spec.Verify(root, signature) != nil || spec.Installation != s.installation || spec.Caller != s.caller {
		return ErrUnverified
	}
	for _, r := range spec.Roles {
		if r.Channel == s.channel && r.PID == int64(os.Getpid()) && bytes.Equal(r.Public, s.Public()) {
			s.manifest = Digest(spec.Bytes())
			return nil
		}
	}
	return ErrUnverified
}
