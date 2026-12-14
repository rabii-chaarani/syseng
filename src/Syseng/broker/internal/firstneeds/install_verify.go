package firstneeds

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var ErrUnverified = errors.New("managed deployment is unavailable or out of scope")

func Digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (s InstallSpec) Verify(key ed25519.PublicKey, signature []byte) error {
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, s.Bytes(), signature) {
		return ErrUnverified
	}
	if s.Caller.Role != api.CallerRoleAgent || s.Caller.ProjectId != s.State.Base.Scope.ProjectId || !s.hasScope() {
		return ErrUnverified
	}
	if !s.validRoles(key) {
		return ErrUnverified
	}
	return nil
}
