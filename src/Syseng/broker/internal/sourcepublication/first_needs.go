package sourcepublication

import "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

const FirstNeedsUnavailable = "current first Needs schedule is unavailable"

// No schedule, version, or private receipt is public evidence.
func allowedDesignOutcome(reply contracts.DesignReply) bool {
	return reply.Outcome == contracts.UC01OutcomeQuestion || (reply.Outcome == contracts.UC01OutcomeUnavailable && reply.Reason == FirstNeedsUnavailable)
}
