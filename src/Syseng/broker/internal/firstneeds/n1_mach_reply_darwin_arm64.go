//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// AwaitReply answers any number of fresh request-bound challenges, then acknowledges one signed typed reply.
func (c *N1MachClient) AwaitReply(ctx context.Context) (N1MachReply, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var empty N1MachReply
	if ctx.Err() != nil || c.current == nil || c.current.observed || !c.live() {
		return empty, ErrUnverified
	}
	for {
		data, err := c.wire.receiveN1(ctx, n1BrokerWire)
		if err != nil {
			c.wire.close()
			return empty, ErrUnverified
		}
		frame, err := readSignedJSON[n1MachBrokerFrame](data, c.brokerPublic)
		if err != nil || !c.live() {
			c.wire.close()
			return empty, ErrUnverified
		}
		switch frame.Type {
		case "challenge":
			challenge, err := decodeN1Challenge(frame.Body)
			if err != nil || c.checkChallenge(challenge) != nil || c.seenChallenges[challenge.Challenge.Nonce] ||
				!c.current.admitted && (challenge.Challenge.Request.Purpose != "admit" || challenge.Challenge.Request.Interview.Exchange != challenge.Challenge.Request.Exchange) ||
				c.current.admitted && challenge.Challenge.Request.Purpose == "admit" {
				c.wire.close()
				return empty, ErrUnverified
			}
			signature, err := c.signer.Respond(challenge.Challenge)
			var replyChallenge bc.UC01ManagedMessageChallenge
			if c.current.admitted {
				if !c.current.hasReplyChallenge || c.current.replyChallengeUsed {
					c.wire.close()
					return empty, ErrUnverified
				}
				replyChallenge = c.current.replyChallenge
			} else {
				var ok bool
				replyChallenge, ok = n1MachReplyChallengeFor(c.spec, c.role.Channel, c.manifest, c.brokerPin.Service,
					challenge.ConnectionID, challenge.Challenge.Request.Exchange, c.current.attempt.AttemptId, rand.Text(),
					n1MachBrokerLifetime(c.brokerPeer), n1MachRoleLifetime(c.identity))
				if !ok || c.seenReplyChallenges[replyChallenge.ChallengeId] {
					c.wire.close()
					return empty, ErrUnverified
				}
			}
			proofID := rand.Text()
			proof := n1MachProofBody{Type: "proof", MessageID: proofID, SessionID: c.manifest,
				SourceMessageID: challenge.MessageID, SourceMessageDigest: challenge.MessageDigest,
				ConnectionID: challenge.ConnectionID, Challenge: challenge.Challenge, ChallengeSignature: signature,
				ReplyChallenge: &replyChallenge}
			proofData, marshalErr := marshalSignedFrame(proof, c.roleKey)
			if err != nil || marshalErr != nil || c.seenProofs[proofID] || !c.live() ||
				c.wire.send(n1RoleWire, proofData) != nil || !c.live() {
				c.wire.close()
				return empty, ErrUnverified
			}
			c.seenProofs[proofID] = true
			c.seenChallenges[challenge.Challenge.Nonce] = true
			c.current.request = challenge.Challenge.Request
			if challenge.Challenge.Request.Purpose == "admit" {
				c.current.admission = challenge.Challenge.Request
				c.current.replyChallenge = replyChallenge
				c.current.hasReplyChallenge = true
				c.seenReplyChallenges[replyChallenge.ChallengeId] = true
				c.current.admitted = true
			}
		case "reply":
			reply, err := decodeN1Reply(frame.Body)
			if err != nil || c.checkReply(reply) != nil {
				c.wire.close()
				return empty, ErrUnverified
			}
			replyDigest := Digest(data)
			replyBytes, err := json.Marshal(reply.Reply)
			if err != nil {
				c.wire.close()
				return empty, ErrUnverified
			}
			payloadDigest := Digest(replyBytes)
			ack := n1MachAck{Type: "ack", MessageID: reply.MessageID, SessionID: reply.SessionID, AttemptID: reply.AttemptID,
				EffectID: reply.EffectID, ReplyDigest: replyDigest, ReplyChallengeID: reply.Proof.ChallengeId,
				ReplyChallenge: reply.Proof, AckMessageID: rand.Text()}
			ack.Signature = ed25519.Sign(c.roleKey, n1MachAckBytes(ack))
			if ctx.Err() != nil || !c.live() || c.wire.send(n1RoleWire, signedJSON(ack)) != nil || !c.live() {
				c.wire.close()
				return empty, ErrUnverified
			}
			c.current.replyChallengeUsed = true
			confirmData, err := c.wire.receiveN1(ctx, n1BrokerWire)
			if err != nil {
				c.wire.close()
				return empty, ErrUnverified
			}
			confirm, err := readSignedJSON[n1MachBrokerFrame](confirmData, c.brokerPublic)
			if err != nil || confirm.Type != "ack-confirmed" || !c.live() {
				c.wire.close()
				return empty, ErrUnverified
			}
			var receipt N1MachReplyReceipt
			if decodeSignedJSON(confirm.Body, &receipt) != nil || !bytes.Equal(confirm.Body, signedJSON(receipt)) ||
				receipt.MessageID != reply.MessageID || receipt.SessionID != reply.SessionID || receipt.AttemptID != reply.AttemptID ||
				receipt.EffectID != reply.EffectID || receipt.ReplyDigest != replyDigest || receipt.PayloadDigest != payloadDigest ||
				receipt.ReplyChallengeID != reply.Proof.ChallengeId ||
				receipt.AckMessageID != ack.AckMessageID {
				c.wire.close()
				return empty, ErrUnverified
			}
			c.current.observed = true
			return N1MachReply{MessageID: reply.MessageID, SessionID: reply.SessionID, AttemptID: reply.AttemptID,
				EffectID: reply.EffectID, Reply: reply.Reply, Proof: reply.Proof}, nil
		default:
			c.wire.close()
			return empty, ErrUnverified
		}
	}
}
