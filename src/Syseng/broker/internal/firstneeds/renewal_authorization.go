package firstneeds

import (
	"bytes"
	"crypto/ed25519"
)

// Replacing the two launch records must account for every changed byte.
// Verify fixes channel identity and order independently of the caller.
func (r Renewal) Authorized(root ed25519.PublicKey) bool {
	expected := r.Prior
	expected.Roles = r.Next.Roles
	return bytes.Equal(expected.Bytes(), r.Next.Bytes()) &&
		r.Next.Verify(root, r.Signature) == nil && ed25519.Verify(root, r.Bytes(), r.Permit)
}
