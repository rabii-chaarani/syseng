//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"encoding/json"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"os"
)

func (c *N1MachClient) checkChallenge(challenge n1MachChallengeBody) error {
	if challenge.Challenge.Request.Purpose == "renew" || c.current == nil || challenge.MessageID != c.current.received.MessageID ||
		challenge.MessageDigest != c.current.received.MessageDigest || c.checkConnection(challenge.ConnectionID) != nil ||
		challenge.Challenge.Installation != c.spec.Installation || challenge.Challenge.Manifest != c.manifest || challenge.Challenge.Channel != c.role.Channel ||
		!n1MachRequestMatches(c.spec, c.current.attempt, challenge.Challenge.Request) {
		return ErrUnverified
	}
	return nil
}

func (c *N1MachClient) checkReply(reply n1MachReplyBody) error {
	if c.current == nil || reply.MessageID == "" || reply.EffectID == "" || reply.ConnectionID == "" ||
		reply.SessionID != c.manifest || reply.AttemptID != c.current.attempt.AttemptId || reply.RequestMessageID != c.current.received.MessageID ||
		c.checkConnection(reply.ConnectionID) != nil || !c.current.hasReplyChallenge || c.current.replyChallengeUsed ||
		c.current.admission.Purpose != "admit" {
		return ErrUnverified
	}
	proof := reply.Proof
	replyBytes, err := json.Marshal(reply.Reply)
	if err != nil || c.current.admission.Exchange.InvocationId == "" || c.current.admission.Exchange.RequestId == "" ||
		c.current.admission.Interview.Exchange != c.current.admission.Exchange || proof.Scope.Exchange.InvocationId == "" ||
		proof.Scope.Exchange.RequestId == "" || c.spec.State.PolicyRevision == "" {
		return ErrUnverified
	}
	expectedEffect := sourcepublication.ReplyEffectID(proof.Scope.Exchange.InvocationId)
	want := c.current.replyChallenge
	want.MessageIdentity = reply.MessageID
	want.CanonicalFingerprint = Digest(replyBytes)
	if reply.EffectID != expectedEffect || proof.Scope.Exchange != c.current.admission.Exchange ||
		proof.Scope.PolicyRevision != c.spec.State.PolicyRevision || proof.Scope.ReplyEffectId == nil ||
		*proof.Scope.ReplyEffectId != expectedEffect || !bytes.Equal(signedJSON(proof), signedJSON(want)) {
		return ErrUnverified
	}
	return nil
}

func (c *N1MachClient) checkConnection(id string) error {
	if id == "" || c.connection != "" && c.connection != id {
		return ErrUnverified
	}
	c.connection = id
	return nil
}

func (c *N1MachClient) live() bool {
	if c.wire == nil || !c.wire.live() {
		return false
	}
	actual, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	return err == nil && actual == c.identity
}

func (c *N1MachClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.wire != nil {
		c.wire.close()
	}
	clear(c.roleKey)
	clear(c.signer.key)
}
