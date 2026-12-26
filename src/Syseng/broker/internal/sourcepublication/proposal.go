package sourcepublication

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ForReply encodes the exact typed reply and derives its modeled proposal.
func ForReply(invocationID string, reply contracts.SourceGenerationReply) (brokercontracts.StagedEffect, []byte, error) {
	if invocationID == "" || !utf8.ValidString(invocationID) || !validReplyText(reply) {
		return brokercontracts.StagedEffect{}, nil, errors.New("invalid UC05 publication identity or reply text")
	}
	return encodeReply(invocationID, reply)
}

func ReplyEffectID(invocationID string) string { return "publishReply:" + invocationID }

func encodeReply(invocationID string, reply contracts.WorkflowReply) (brokercontracts.StagedEffect, []byte, error) {
	body, err := json.Marshal(reply)
	if err != nil {
		return brokercontracts.StagedEffect{}, nil, err
	}
	payload, err := json.Marshal(struct {
		InvocationID string          `json:"invocationId"`
		Reply        json.RawMessage `json:"reply"`
	}{InvocationID: invocationID, Reply: body})
	if err != nil {
		return brokercontracts.StagedEffect{}, nil, err
	}
	return brokercontracts.StagedEffect{
		EffectId: ReplyEffectID(invocationID),
		Kind:     brokercontracts.EffectKindPublishReply,
		Target:   fmt.Sprintf("sha256:%x", sha256.Sum256(payload)),
	}, body, nil
}
