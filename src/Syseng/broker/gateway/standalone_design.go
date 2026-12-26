package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// StandaloneEffect always obtains a new policy transaction. Never retain
// one while waiting for human input.
func (p *SourcePublication) StandaloneEffect(ctx context.Context, policy CurrentSourcePolicy, use func(context.Context) error) error {
	if p == nil || p.authority == nil || !p.authority.standalone || !p.canStageDraft(ctx) || policy == nil || use == nil || !observationwire.StandaloneDesignEnabled() {
		return errNativeDraft
	}
	a := p.authority
	used := false
	outcome, err := a.withCurrentPolicy(ctx, policy, func(fence context.Context, current bc.StoredAttemptPolicy) (string, error) {
		if !p.canStageDraft(fence) || current.PolicyRevision != a.revision {
			return "", errNativeDraft
		}
		verdict, e := a.checkCurrentPublication(fence, current)
		if e != nil || verdict != sourceEffectProduced {
			return verdict, e
		}
		used = true
		if e = use(fence); e != nil {
			return "", e
		}
		if !p.canStageDraft(fence) {
			return "", errNativeDraft
		}
		return verdict, nil
	})
	if err != nil {
		return err
	}
	if !used || outcome != sourceEffectProduced {
		return errNativeDraft
	}
	return nil
}

// Pin the resolved status to this invocation before the ordinary one-use
// publication gate rechecks current policy.
func (p *SourcePublication) StandaloneReply(ctx context.Context, r api.DesignReply) (*bc.StagedWorkflowResult, error) {
	if p == nil || p.authority == nil || !p.authority.standalone || !p.canStageDraft(ctx) || !observationwire.StandaloneDesignEnabled() {
		return nil, errNativeDraft
	}
	id := p.authority.invocationID
	effect, data, e := sourcepublication.ForStandaloneDesign(id, r)
	if e != nil || !p.authority.firstStarted.CompareAndSwap(false, true) {
		return nil, errNativeDraft
	}
	p.check = func(invocation string, staged *bc.StagedWorkflowResult) ([]byte, error) {
		if !observationwire.StandaloneDesignEnabled() || id != invocation || staged == nil || len(staged.Effects) != 1 || staged.Effects[0] != effect {
			return nil, errNativeDraft
		}
		got, ok := staged.Reply.(api.DesignReply)
		body, e := json.Marshal(got)
		if !ok || e != nil || !bytes.Equal(data, body) {
			return nil, errNativeDraft
		}
		return bytes.Clone(data), nil
	}
	return &bc.StagedWorkflowResult{Reply: r, Effects: []bc.StagedEffect{effect}}, nil
}
