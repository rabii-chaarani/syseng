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

// ForReply derives the modeled proposal from an invocation and its exact typed reply.
func ForReply(invocationID string, reply contracts.SourceGenerationReply) (brokercontracts.StagedEffect, error) {
	if invocationID == "" || !utf8.ValidString(invocationID) || !validReplyText(reply) {
		return brokercontracts.StagedEffect{}, errors.New("invalid UC05 publication identity or reply text")
	}
	payload, err := json.Marshal(struct {
		InvocationID string                          `json:"invocationId"`
		Reply        contracts.SourceGenerationReply `json:"reply"`
	}{InvocationID: invocationID, Reply: reply})
	if err != nil {
		return brokercontracts.StagedEffect{}, err
	}
	return brokercontracts.StagedEffect{
		EffectId: "publishReply:" + invocationID,
		Kind:     brokercontracts.EffectKindPublishReply,
		Target:   fmt.Sprintf("sha256:%x", sha256.Sum256(payload)),
	}, nil
}
