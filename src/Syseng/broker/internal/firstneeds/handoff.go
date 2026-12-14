package firstneeds

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
)

// ServeLaunch handles a private one-process handoff. Root and the expected
// interview are supplied by the protected launcher, never by this stream.
// Deployment must authenticate the process at both ends before invoking it.
func (s *LaunchSigner) ServeLaunch(root ed25519.PublicKey, conn io.ReadWriter) error {
	out, in := json.NewEncoder(conn), json.NewDecoder(conn)
	in.DisallowUnknownFields()
	if err := out.Encode(s.Public()); err != nil {
		return err
	}
	var registration Enrollment
	if err := in.Decode(&registration); err != nil {
		return err
	}
	if err := s.Enroll(root, registration.Spec, registration.Signature); err != nil {
		return err
	}
	if err := out.Encode(Digest(registration.Spec.Bytes())); err != nil {
		return err
	}
	return s.serveChallenges(in, out)
}

func (s *LaunchSigner) serveChallenges(in *json.Decoder, out *json.Encoder) error {
	for {
		var challenge Challenge
		if err := in.Decode(&challenge); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		// Respond always returns a nil signature on a refusal.
		signature, _ := s.Respond(challenge)
		if err := out.Encode(signature); err != nil {
			return err
		}
	}
}

type Enrollment struct {
	Spec      InstallSpec
	Signature []byte
}
