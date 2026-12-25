package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (p *SourcePublication) checkedDraftPayload(invocation string, staged *bc.StagedWorkflowResult) ([]byte, error) {
	settled := p.authority.draftSettled.Load()
	if settled == nil || staged == nil || len(staged.Effects) != 1 {
		return nil, errNativeDraft
	}
	reply, ok := staged.Reply.(api.DesignReply)
	expected, effect, body, err := sourcepublication.DraftUnavailable(invocation)
	if settled.Outcome != api.UC01OutcomeUnavailable {
		expected = *settled
		effect, body, err = sourcepublication.ForManagedDraft(invocation, expected)
	}
	if err != nil || !ok || reply != *settled || reply != expected || staged.Effects[0] != effect {
		return nil, errNativeDraft
	}
	return body, nil
}

func (p *SourcePublication) canStageDraft(ctx context.Context) bool {
	return errors.Join(ctx.Err(), p.authority.lifetime.Err()) == nil && !p.authority.used.Load()
}
