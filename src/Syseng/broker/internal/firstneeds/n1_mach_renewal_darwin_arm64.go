//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"crypto/rand"
)

// AnswerRenewal handles the separately scoped liveness challenge before the first typed lane message.
func (c *N1MachClient) AnswerRenewal(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() != nil || c.current != nil || !c.live() {
		return ErrUnverified
	}
	if c.helloLocked(ctx) != nil {
		return ErrUnverified
	}
	data, err := c.wire.receiveN1(ctx, n1BrokerWire)
	if err != nil {
		c.wire.close()
		return ErrUnverified
	}
	frame, err := readSignedJSON[n1MachBrokerFrame](data, c.brokerPublic)
	if err != nil || frame.Type != "challenge" {
		c.wire.close()
		return ErrUnverified
	}
	challenge, err := decodeN1Challenge(frame.Body)
	if err != nil || challenge.Challenge.Request != renewalProbe(c.spec.Caller, c.manifest) || challenge.MessageID != "" || challenge.MessageDigest != "" ||
		c.seenChallenges[challenge.Challenge.Nonce] ||
		c.checkConnection(challenge.ConnectionID) != nil || challenge.Challenge.Installation != c.spec.Installation ||
		challenge.Challenge.Manifest != c.manifest || challenge.Challenge.Channel != c.role.Channel {
		c.wire.close()
		return ErrUnverified
	}
	signature, err := c.signer.Respond(challenge.Challenge)
	proofID := rand.Text()
	proof := n1MachProofBody{Type: "proof", MessageID: proofID, SessionID: c.manifest, ConnectionID: challenge.ConnectionID,
		Challenge: challenge.Challenge, ChallengeSignature: signature}
	data, marshalErr := marshalSignedFrame(proof, c.roleKey)
	if err != nil || marshalErr != nil || c.seenProofs[proofID] || !c.live() || c.wire.send(n1RoleWire, data) != nil || !c.live() {
		c.wire.close()
		return ErrUnverified
	}
	c.seenProofs[proofID] = true
	c.seenChallenges[challenge.Challenge.Nonce] = true
	return nil
}
