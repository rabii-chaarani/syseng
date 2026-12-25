package broker

import (
	"context"
	"maps"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type needsFailure struct {
	pr.RegisteredNeedsPolicy
	session *nativeNeeds
	reason  string
}

// Hold all registration and authority comparisons across the actual write.
func (f *needsFailure) WithCurrentPolicy(ctx context.Context, a api.AgentAttempt, use func(context.Context, bc.StoredAttemptPolicy) error) (bool, error) {
	return f.RegisteredNeedsPolicy.WithCurrentPolicy(ctx, a, func(fence context.Context, policy bc.StoredAttemptPolicy) error {
		if !f.session.live(fence) {
			return errNeedsUnavailable
		}
		return use(fence, policy)
	})
}

func (w *needsWriter) handoff(ctx context.Context) func(dc.ReviewTransaction, owner.UC01StageReview) (api.DesignReply, error) {
	n := w.session
	return func(tx dc.ReviewTransaction, stage owner.UC01StageReview) (api.DesignReply, error) {
		if !n.live(ctx) || w.observed == nil {
			return api.DesignReply{}, errNeedsUnavailable
		}
		if stage.Outcome == api.UC01OutcomeFailed && stage.Offered == nil && tx == nil {
			return w.failedNeeds(stage.CheckEvidence)
		}
		if stage.Outcome != api.UC01OutcomeQuestion || stage.Offered == nil || !dc.CheckReviewHandoff(ctx, tx, n.reviewer, *stage.Offered) {
			return api.DesignReply{}, errNeedsUnavailable
		}
		n.transaction = tx
		return api.DesignReply{Outcome: api.UC01OutcomeQuestion, Reason: "awaiting an engineer response"}, nil
	}
}

func (w *needsWriter) failedNeeds(check *owner.UC01CheckResult) (api.DesignReply, error) {
	var empty api.DesignReply
	if check == nil || check.Outcome != api.UC01OutcomeFailed || len(check.Findings) != 1 ||
		!slices.Equal(check.Recipients, []bc.UC01Actor{bc.UC01ActorEngineer, bc.UC01ActorAgent}) {
		return empty, errNeedsUnavailable
	}
	finding := check.Findings[0]
	ids := slices.Sorted(maps.Keys(w.session.sites))
	if !slices.Equal(ids, slices.Sorted(slices.Values(finding.AffectedElements))) {
		return empty, errNeedsUnavailable
	}
	reason, ok := sourcepublication.NameConflict(finding.Rule, ids)
	if !ok {
		return empty, errNeedsUnavailable
	}
	w.session.failure = &needsFailure{*w.observed, w.session, reason}
	return api.DesignReply{Outcome: api.UC01OutcomeFailed, Reason: reason}, nil
}
