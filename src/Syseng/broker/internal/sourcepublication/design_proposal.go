package sourcepublication

import (
	"errors"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"unicode/utf8"
)

// ForDesignReply binds the exact modeled no-effect question to its publication.
func ForDesignReply(invocationID string, reply contracts.DesignReply) (brokercontracts.StagedEffect, []byte, error) {
	if invocationID == "" || !utf8.ValidString(invocationID) ||
		reply.Outcome != contracts.UC01OutcomeQuestion || !utf8.ValidString(reply.Reason) ||
		reply.Reason == "" || reply.StageEvidence != nil || reply.FinalEvidence != nil {
		return brokercontracts.StagedEffect{}, nil, errors.New("invalid UC01 opening question publication")
	}
	return encodeReply(invocationID, reply)
}
