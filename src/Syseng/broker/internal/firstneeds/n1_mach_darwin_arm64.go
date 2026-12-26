//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"context"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	n1RoleWire byte = 31 + iota
	n1BrokerWire
	n1AdapterService = "local.syseng.codebasegraph.needs.adapter"
	n1HostService    = "local.syseng.codebasegraph.needs.host"
)

type n1MachTransport interface {
	send(byte, []byte) error
	receiveN1(context.Context, byte) ([]byte, error)
	receiveN1Hello(context.Context, byte) ([]byte, error)
	live() bool
	close()
}

type N1MachReceived struct {
	Channel       bc.UC01ManagedChannel
	MessageID     string
	SessionID     string
	MessageDigest string
	Dispatch      *api.AgentDispatch
	Attempt       *api.AgentAttempt
}

type N1MachReply struct {
	MessageID, SessionID, AttemptID, EffectID string
	Reply                                     api.DesignReply
	Proof                                     bc.UC01ManagedMessageChallenge
}

type N1MachReplyReceipt struct {
	MessageID, SessionID, AttemptID, EffectID string
	ReplyDigest, PayloadDigest, AckMessageID  string
	ReplyChallengeID                          string
}

type n1MachRoleFrame struct {
	Type          string          `json:"type"`
	MessageID     string          `json:"messageId,omitempty"`
	SessionID     string          `json:"sessionId,omitempty"`
	MessageDigest string          `json:"messageDigest,omitempty"`
	Payload       json.RawMessage `json:"payload,omitempty"`
	Signature     []byte          `json:"signature,omitempty"`
}

type n1MachBrokerFrame struct {
	Type string          `json:"type"`
	Body json.RawMessage `json:"body"`
}

type n1MachChallengeBody struct {
	Challenge     Challenge `json:"challenge"`
	MessageID     string    `json:"messageId,omitempty"`
	MessageDigest string    `json:"messageDigest,omitempty"`
	ConnectionID  string    `json:"connectionId"`
}

type n1MachProofBody struct {
	Type                string                          `json:"type"`
	MessageID           string                          `json:"messageId"`
	SessionID           string                          `json:"sessionId"`
	SourceMessageID     string                          `json:"sourceMessageId,omitempty"`
	SourceMessageDigest string                          `json:"sourceMessageDigest,omitempty"`
	ConnectionID        string                          `json:"connectionId"`
	Challenge           Challenge                       `json:"challenge"`
	ChallengeSignature  []byte                          `json:"challengeSignature"`
	ReplyChallenge      *bc.UC01ManagedMessageChallenge `json:"replyChallenge,omitempty"`
}

type n1MachDispatchPayload struct {
	Type      string           `json:"type"`
	MessageID string           `json:"messageId"`
	SessionID string           `json:"sessionId"`
	Attempt   api.AgentAttempt `json:"attempt"`
	Request   json.RawMessage  `json:"request"`
}

type n1MachAttemptPayload struct {
	Type      string           `json:"type"`
	MessageID string           `json:"messageId"`
	SessionID string           `json:"sessionId"`
	Attempt   api.AgentAttempt `json:"attempt"`
}

type n1MachReplyBody struct {
	MessageID        string                         `json:"messageId"`
	SessionID        string                         `json:"sessionId"`
	AttemptID        string                         `json:"attemptId"`
	RequestMessageID string                         `json:"requestMessageId"`
	ConnectionID     string                         `json:"connectionId"`
	EffectID         string                         `json:"effectId"`
	Reply            api.DesignReply                `json:"reply"`
	Proof            bc.UC01ManagedMessageChallenge `json:"proof"`
}

type n1MachAck struct {
	Type             string                         `json:"type"`
	MessageID        string                         `json:"messageId"`
	SessionID        string                         `json:"sessionId"`
	AttemptID        string                         `json:"attemptId"`
	EffectID         string                         `json:"effectId"`
	ReplyDigest      string                         `json:"replyDigest"`
	ReplyChallengeID string                         `json:"replyChallengeId"`
	ReplyChallenge   bc.UC01ManagedMessageChallenge `json:"replyChallenge"`
	AckMessageID     string                         `json:"ackMessageId"`
	Signature        []byte                         `json:"signature"`
}

type n1MachPending struct {
	received           N1MachReceived
	proof              N1MachReceived
	attempt            api.AgentAttempt
	request            Request
	admission          Request
	replyChallenge     bc.UC01ManagedMessageChallenge
	proved             bool
	observed           bool
	admitted           bool
	hasReplyChallenge  bool
	replyChallengeUsed bool
	publishing         bool
}
