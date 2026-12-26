package sourcepublication

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ForDesignReply binds the exact no-effect question or unavailable result.
func ForDesignReply(invocationID string, reply contracts.DesignReply) (brokercontracts.StagedEffect, []byte, error) {
	if invocationID == "" || !utf8.ValidString(invocationID) ||
		reply.Standalone != nil || !allowedDesignOutcome(reply) || !utf8.ValidString(reply.Reason) ||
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

// ForManagedDraft also admits an already authorized failure display. The
// one-use admission pins the exact bytes before checking the staged effect.
func ForManagedDraft(id string, r contracts.DesignReply) (brokercontracts.StagedEffect, []byte, error) {
	if r.Standalone != nil {
		return brokercontracts.StagedEffect{}, nil, errors.New("standalone status on managed route")
	}
	if r.Outcome == contracts.UC01OutcomeQuestion && r.Reason == "awaiting an engineer response" {
		return ForDesignReply(id, r)
	}
	if r.Outcome != contracts.UC01OutcomeFailed || id == "" || !utf8.ValidString(id) || r.StageEvidence != nil || r.FinalEvidence != nil || !failureDisplay.MatchString(r.Reason) {
		return brokercontracts.StagedEffect{}, nil, errors.New("invalid failure display")
	}
	return encodeReply(id, r)
}

var failureDisplay = regexp.MustCompile("^name-resolution/name-conflict affects [A-Za-z0-9_]+(, [A-Za-z0-9_]+)+$")

// NameConflict builds the same plain display for both authorized recipients.
func NameConflict(rule string, ids []string) (string, bool) {
	if rule != "name-resolution/name-conflict" || len(ids) < 2 {
		return "", false
	}
	for _, id := range ids {
		if !elementID.MatchString(id) {
			return "", false
		}
	}
	return rule + " affects " + strings.Join(ids, ", "), true
}

var elementID = regexp.MustCompile("^[A-Za-z0-9_]+$")

func ForStandaloneDesign(id string, r contracts.DesignReply) (brokercontracts.StagedEffect, []byte, error) {
	if id == "" || r.Reason == "" || r.StageEvidence != nil || r.FinalEvidence != nil {
		return brokercontracts.StagedEffect{}, nil, errors.New("invalid standalone result")
	}
	if r.Standalone == nil && r.Outcome != contracts.UC01OutcomeRejected {
		return ForDesignReply(id, r)
	}
	return encodeReply(id, r)
}
