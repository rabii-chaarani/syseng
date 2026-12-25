//go:build syseng_codebasegraph

package projectRecords

import (
	"crypto/ed25519"
	"testing"
)

func TestN1DetachedPolicyProof(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	consent := CodebaseGraphConsent{Challenge: [32]byte{1}, EngineerKey: public}
	message, err := consent.PolicyMessage()
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(key, message)
	if consent.VerifyPolicy(sig) != nil {
		t.Fatal("canonical proof rejected")
	}
	other := consent
	other.Challenge[0]++
	if other.VerifyPolicy(sig) == nil {
		t.Fatal("accepted a different challenge")
	}
	other = consent
	other.EngineerKey, _, _ = ed25519.GenerateKey(nil)
	if other.VerifyPolicy(sig) == nil {
		t.Fatal("accepted a different key")
	}
	message[len(message)-1] ^= 1
	if consent.VerifyPolicy(ed25519.Sign(key, message)) == nil {
		t.Fatal("accepted altered policy bytes")
	}
	sig[0] ^= 1
	if consent.VerifyPolicy(sig) == nil || consent.VerifyPolicy(nil) == nil || (CodebaseGraphConsent{}).VerifyPolicy(sig) == nil {
		t.Fatal("accepted invalid proof")
	}
}
