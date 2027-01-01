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
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
)

func ReviewStandaloneFinal(ctx context.Context, cfg NativeGoSourceConfig, data []byte, prompt StandaloneReviewer) (string, error) {
	if prompt == nil {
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
	_, phase, err := continueStandaloneFinal(ctx, a, store, effect, data, "", cfg.SysMLExecutable, cfg.ScratchParent, prompt)
	return phase, err
}

func continueStandaloneFinal(ctx context.Context, a api.AgentAttempt, store *pr.PolicyStore, effect func(func(context.Context) error) error, data []byte, design, sysml, scratch string, prompt StandaloneReviewer) (st.Checkpoint, string, error) {
	var q st.Qualification
	if json.Unmarshal(data, &q) != nil || q.Design == "" || prompt == nil && (design != q.Design || os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1") {
		return st.Checkpoint{}, "", errNeedsUnavailable
	}
	f := dc.StandaloneFinal{Qualification: q, Prompt: prompt, Reviewer: api.AuthenticatedCaller{ProjectId: a.Caller.ProjectId, PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}}
	err := effect(func(c context.Context) error {
		var e error
		f.History, e = store.LoadStandalone(c, a, q.Design)
		if e != nil {
			return e
		}
		if len(f.History) > 0 && f.History[0].PolicyRevision != "" {
			if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
				return errNeedsUnavailable
			}
			f.Settings, e = store.StandaloneSelection(c, a, q.Design)
			if e != nil {
				return e
			}
			f.Settings.AvailablePoints = dc.WorkspacePoints()
		}
		f.Current, e = store.StandaloneFinalStatus(c, a, q.Design)
		return e
	})
	if err != nil {
		return st.Checkpoint{}, "", err
	}
	if prompt == nil && f.Settings.PolicyRevision == "" {
		return f.Current, "", nil
	}
	f.Check = func(c context.Context, files []bc.SourceFile, run bool) ([]map[string]string, error) {
		return adapter.QualifyStandalone(c, sysml, scratch, q, files, run)
	}
	f.Save = func(previous, next st.Checkpoint) error {
		return effect(func(c context.Context) error {
			if next.PolicyRevision != "" && os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
				return errNeedsUnavailable
			}
			return store.TransitionStandalone(c, a, q.Design, f.History, previous, next)
		})
	}
	phase, err := f.Review(ctx)
	return f.Current, phase, err
}
