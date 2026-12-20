//go:build syseng_enrollment

package enrollment

import (
	"crypto/sha256"
	"encoding/binary"
)

// Digest binds every fixed-width field, including the observed OS starts.
func (r Roster) Digest() [32]byte {
	encoded, err := binary.Append(nil, binary.BigEndian, r)
	if err != nil {
		panic("invalid fixed enrollment layout")
	}
	return sha256.Sum256(encoded)
}

func ScopeDigest() [32]byte {
	return sha256.Sum256([]byte("project=disposable407|profile=native-test|principal=installer407"))
}
func (r Roster) GrantID(role Role) [32]byte {
	return sha256.Sum256(append(r.Generation[:], byte(role)))
}
