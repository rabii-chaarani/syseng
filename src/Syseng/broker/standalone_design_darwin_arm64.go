//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
	"os"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type StandaloneReviewer func(context.Context, string, string, string, string, []bc.SourceFile) (string, error)

func (routes nativeGoSourceRoutes) runStandalone(ctx context.Context, p *gateway.SourcePublication, call api.AgentDispatch, report api.AttemptReport, writer *nativeSourceWriter) (api.AttemptReport, error) {
	if routes.reviewer == nil || routes.needs != nil || routes.managed != nil || routes.policy == nil || writer.attested != nil {
		return report, errNeedsUnavailable
	}
	a := call.Attempt
	effect := func(use func(context.Context) error) error {
		if err := writer.beforeWrite(ctx); err != nil {
			return err
		}
		return p.StandaloneEffect(ctx, routes.policy, use)
	}
	design := dc.Standalone{Project: a.Caller.ProjectId}
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") == "1" {
		design.Selection = func(_ context.Context, id string) (selection api.ApprovalSettings, err error) {
			err = effect(func(f context.Context) error {
				if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
					return pr.ErrStandaloneStale
				}
				var e error
				selection, e = routes.policy.StandaloneSelection(f, a, id)
				return e
			})
			return
		}
	}
	var checkpoint st.Checkpoint
	var workspace bool
	design.Read = func(_ context.Context, id string) (history []st.Revision, err error) {
		err = effect(func(f context.Context) error {
			var e error
			history, e = routes.policy.LoadStandalone(f, a, id)
			if e == nil && len(history) > 0 {
				workspace = history[0].PolicyRevision != ""
				checkpoint, e = routes.policy.StandaloneFinalStatus(f, a, id)
			}
			return e
		})
		return
	}
	design.Save = func(_ context.Context, id string, needs api.UC01CapturedNeeds, prior string, next st.Revision) error {
		e := effect(func(f context.Context) error {
			if e := writer.beforeWrite(f); e != nil {
				return e
			}
			if next.PolicyRevision != "" && os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
				return pr.ErrStandaloneStale
			}
			return routes.policy.SaveStandalone(f, a, id, needs, prior, next)
		})
		if e == nil {
			writer.editCommitted = true
			report.EffectOutcomes = append(report.EffectOutcomes, "effect produced")
		}
		return e
	}
	request := call.Request.(api.DesignCall)
	design.Validate = func(c context.Context, files []bc.SourceFile) ([]string, error) {
		if e := effect(writer.beforeWrite); e != nil {
			return nil, e
		}
		stage := request.Draft.StageName
		points := dc.WorkspacePoints()
		architecture := stage == st.Stages()[3] || slices.Contains(points[6:11], stage)
		return adapter.ValidateStandaloneStage(c, routes.providers.sysml, routes.providers.scratchParent, files, architecture)
	}
	design.Review = func(c context.Context, project, stage, revision, fp string, files []bc.SourceFile) (string, error) {
		if e := effect(writer.beforeWrite); e != nil {
			return "", e
		}
		return routes.reviewer(c, project, stage, revision, fp, files)
	}
	reply, err := design.Submit(ctx, request)
	if errors.Is(err, pr.ErrStandaloneStale) {
		reply = api.DesignReply{Outcome: api.UC01OutcomeRejected, Reason: "The design has changed. Read its status before trying again."}
	} else if err != nil {
		return report, sourceRefusal("Standalone design unavailable. Check the current revision before resubmitting.")
	}
	if status := reply.Standalone; workspace && status != nil && status.Status == "approved" && status.NextStage == "Final validation" && len(routes.qualification) > 0 {
		before := checkpoint.Key
		checkpoint, _, err = continueStandaloneFinal(ctx, a, routes.policy, effect, routes.qualification, status.DesignId, routes.providers.sysml, routes.providers.scratchParent, nil)
		if checkpoint.Key != before && checkpoint.Key != "" {
			writer.editCommitted = true
			report.EffectOutcomes = append(report.EffectOutcomes, "effect produced")
		}
		if err != nil {
			return report, sourceRefusal("Final validation is unavailable. Check the enrolled assembly, assessment and simulation evidence.")
		}
	}
	if workspace && len(routes.qualification) == 0 && checkpoint.Key != "" {
		return report, sourceRefusal("Final validation requires the current enrolled qualification.")
	}
	if status := reply.Standalone; status != nil && checkpoint.Key != "" {
		if err := dc.ApplyStandaloneCheckpoint(&reply, checkpoint, a.Caller.ProjectId); err != nil {
			return report, err
		}
	}
	staged, err := p.StandaloneReply(ctx, reply)
	if err != nil {
		return report, err
	}
	if status := reply.Standalone; status != nil {
		writer.checkStandalone = func(f context.Context) error {
			rows, e := routes.policy.LoadStandalone(f, a, status.DesignId)
			if e != nil {
				return e
			}
			live, e := routes.policy.StandaloneFinalStatus(f, a, status.DesignId)
			if e != nil || live.Key != checkpoint.Key {
				return sourceRefusal("Review changed before publication. Read the latest status.")
			}
			if len(rows) == 0 && status.Revision == "" {
				return nil
			}
			if len(rows) > 0 {
				head := rows[len(rows)-1]
				if head.ID == status.Revision && head.Status == status.Status && head.Fingerprint == status.Fingerprint {
					return nil
				}
			}
			return sourceRefusal("Design changed before publication. Read the latest status.")
		}
	}
	return publishNativeDesign(ctx, p, report, staged, routes.policy, writer)
}
