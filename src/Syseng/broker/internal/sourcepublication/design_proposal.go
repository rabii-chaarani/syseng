package sourcepublication

import (
	"errors"
	"unicode/utf8"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ForDesignReply binds the exact no-effect question or unavailable result.
func ForDesignReply(invocationID string, reply contracts.DesignReply) (brokercontracts.StagedEffect, []byte, error) {
	if invocationID == "" || !utf8.ValidString(invocationID) ||
		!allowedDesignOutcome(reply) || !utf8.ValidString(reply.Reason) ||
		reply.Reason == "" || reply.StageEvidence != nil || reply.FinalEvidence != nil {
		return brokercontracts.StagedEffect{}, nil, errors.New("invalid UC01 opening question publication")
	}
	return encodeReply(invocationID, reply)
}

// DraftUnavailable has no caller-supplied reason, offer, ledger or findings.
func DraftUnavailable(invocationID string) (contracts.DesignReply, brokercontracts.StagedEffect, []byte, error) {
	reply := contracts.DesignReply{Outcome: contracts.UC01OutcomeUnavailable, Reason: "current draft preparation is unavailable"}
	effect, body, err := encodeReply(invocationID, reply)
	return reply, effect, body, err
}
