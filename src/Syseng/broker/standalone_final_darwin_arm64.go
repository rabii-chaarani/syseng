//go:build darwin && arm64

package broker

import (
	"context"
	"crypto/rand"
	"encoding/json"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func ReviewStandaloneFinal(ctx context.Context, cfg NativeGoSourceConfig, data []byte, prompt StandaloneReviewer) (string, error) {
	var q st.Qualification
	if json.Unmarshal(data, &q) != nil || q.Design == "" || prompt == nil {
		return "", errNeedsUnavailable
	}
	store, err := openNativeSourcePolicy(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer store.Close()
	a := api.AgentAttempt{Caller: cfg.Caller, ProfileId: cfg.ProfileID, Operation: "syseng_design", AttemptId: rand.Text()}
	var revision string
	for _, p := range cfg.Policies {
		if p.Operation == a.Operation && p.Caller == cfg.Caller {
			if revision != "" {
				return "", errNeedsUnavailable
			}
			revision = p.PolicyRevision
		}
	}
	var g gateway.OperationGateway
	effect := func(use func(context.Context) error) error {
		return g.StandaloneReviewEffect(ctx, store, a, revision, use)
	}
	f := dc.StandaloneFinal{Qualification: q, Prompt: prompt, Reviewer: api.AuthenticatedCaller{ProjectId: cfg.Caller.ProjectId, PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}}
	err = effect(func(c context.Context) error {
		var e error
		f.History, e = store.LoadStandalone(c, a, q.Design)
		if e != nil {
			return e
		}
		f.Current, e = store.StandaloneFinalStatus(c, a, q.Design)
		return e
	})
	if err != nil {
		return "", err
	}
	f.Check = func(c context.Context, files []bc.SourceFile, run bool) ([]map[string]string, error) {
		return adapter.QualifyStandalone(c, cfg.SysMLExecutable, cfg.ScratchParent, q, files, run)
	}
	f.Save = func(previous, next st.Checkpoint) error {
		return effect(func(c context.Context) error {
			return store.TransitionStandalone(c, a, q.Design, f.History, previous, next)
		})
	}
	return f.Review(ctx)
}
