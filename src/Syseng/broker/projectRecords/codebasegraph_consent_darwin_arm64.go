//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
)

// CodebaseGraphConsent is public enrollment material. The protected controller
// supplies the challenge and pins the observed engineer process's verification key.
type CodebaseGraphConsent struct {
	Challenge   [32]byte
	EngineerKey ed25519.PublicKey
}

func (c CodebaseGraphConsent) identity() (string, error) {
	if c.Challenge == [32]byte{} || len(c.EngineerKey) != ed25519.PublicKeySize || bytes.Equal(c.EngineerKey, make([]byte, ed25519.PublicKeySize)) {
		return "", errDraftDenied
	}
	return draftDigest(append(c.Challenge[:], c.EngineerKey...)), nil
}

// PolicyMessage provides the only bytes the private engineer entry may sign.
// No private key or signing service is available in Records.
func (c CodebaseGraphConsent) PolicyMessage() ([]byte, error) {
	id, err := c.identity()
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(n1Policy(id))
	if err != nil {
		return nil, err
	}
	return draftRuleMessage("policy", body), nil
}

// VerifyPackage requires an independently current anchor and enrolled key.
// A retained package cannot select its own installer, scope or activation.
func (c CodebaseGraphConsent) VerifyPackage(anchor DraftRuleAnchor, raw, inventory []byte) error {
	id, err := c.identity()
	if err != nil || draftDigest(inventory) != pilotInventory {
		return errDraftDenied
	}
	tr, err := verifyDraftRulePackage(raw, anchor, pilotRecords, true)
	if err != nil || tr.Status != "active" {
		return errDraftDenied
	}
	b, _ := canonicalDraftRuleJSON[draftRuleBundle](raw)
	enrollment, _ := canonicalDraftRuleJSON[draftRuleEnrollment](b.Enrollment.Body)
	if enrollment.Enrollment != id || !bytes.Equal(enrollment.EngineerKey, c.EngineerKey) {
		return errDraftDenied
	}
	return nil
}
