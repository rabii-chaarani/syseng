//go:build syseng_codebasegraph

package projectRecords

import "crypto/ed25519"

// VerifyPolicy checks the detached consent before the controller issues a
// package. The controller still owns live peer checks and challenge consumption.
func (c CodebaseGraphConsent) VerifyPolicy(signature []byte) error {
	msg, err := c.PolicyMessage()
	if err != nil || !ed25519.Verify(c.EngineerKey, msg, signature) {
		return errDraftDenied
	}
	return nil
}
