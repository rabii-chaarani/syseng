package firstneeds

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (c *Controller) prove(ctx context.Context, q Request, n int) (bc.UC01ManagedMessageEvidence, error) {
	role := c.spec.Frozen().Roles[n]
	peer := c.peers[n]
	challenge := Challenge{Installation: c.spec.Installation, Manifest: Digest(c.spec.Bytes()), Nonce: rand.Text(), Channel: role.Channel, Request: q}
	if mach, ok := peer.(interface {
		proveMessage(context.Context, Role, Request, Challenge) (bc.UC01ManagedMessageEvidence, error)
	}); ok {
		return mach.proveMessage(ctx, role, q, challenge)
	}
	reply, err := peer.Respond(ctx, challenge)
	if err != nil || !ed25519.Verify(role.Public, challenge.Bytes(), reply) {
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	msg, err := peer.Observe(ctx, role, q)
	if err != nil || msg.Enrollment.PeerProcessId != role.PID || msg.Enrollment.Channel != role.Channel {
		return bc.UC01ManagedMessageEvidence{}, ErrUnverified
	}
	msg.LaunchProof.Enrollment.PublicVerificationKeyId = Digest(role.Public)
	msg.LaunchProof.ChallengeConsumptionId = Digest(reply)
	msg.Received.MessageIdentity = challenge.Nonce
	msg.Received.CanonicalLaneMessageDigest = Digest(challenge.Bytes())
	return msg, nil
}
