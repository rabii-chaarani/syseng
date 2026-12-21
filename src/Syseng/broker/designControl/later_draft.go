package designcontrol

import (
	"context"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// DraftSchedule projects the accepted order and current review ledger. Final
// validation is never a writable stage.
func DraftSchedule(ctx context.Context, selected []string, ledger bc.UC01ReviewLedger) (bc.UC01DraftStageSchedule, error) {
	var empty bc.UC01DraftStageSchedule
	program, err := behaviorProgram()
	if err != nil {
		return empty, err
	}
	input, err := modelvalue.FromGo(selected)
	if err != nil {
		return empty, err
	}
	result, err := program.Run(ctx, "SysengUC01Capture::SelectStageOrder", modelvalue.Slots{"projectOrder": input}, nil)
	if err != nil {
		return empty, err
	}
	order, err := modelvalue.ToGo[[]string](result.Slots["effectiveOrder"], nil)
	if err != nil {
		return empty, err
	}
	return projectSchedule(order, ledger)
}

func projectSchedule(order []string, ledger bc.UC01ReviewLedger) (bc.UC01DraftStageSchedule, error) {
	var empty bc.UC01DraftStageSchedule
	if len(order) < 2 || order[len(order)-1] != "Final validation" {
		return empty, errors.New("missing review stages or final validation")
	}
	schedule := bc.UC01DraftStageSchedule{EffectiveOrder: order, FinalStage: order[len(order)-1]}
	approved := map[string]bool{}
	for _, approval := range ledger.Approved {
		r := approval.ReviewedOffer.Draft.Revision
		approved[r.StageName] = identified(approval.ReviewedOffer.OfferId, r.RevisionKey, r.Fingerprint)
	}
	for i, stage := range order {
		if !identified(stage) || slices.Contains(order[:i], stage) {
			return empty, errors.New("invalid or repeated review stage")
		}
		if stage != schedule.FinalStage && (!approved[stage] || slices.Contains(ledger.Revalidate, stage)) {
			schedule.PendingStages = append(schedule.PendingStages, stage)
		}
	}
	return schedule, nil
}

// PrepareLaterDraft joins Records' current projection with the independently
// observed draft read-set. The result carries no authority to write or approve.
func PrepareLaterDraft(read bc.UC01DraftReadSet, ledger bc.UC01ReviewLedger, draft api.UC01Draft, discussion owner.UC01StageDiscussion) (*api.UC01Draft, string) {
	if read.Schedule == nil || read.CurrentStage != draft.Revision.StageName || read.Request.StageName != read.CurrentStage {
		return nil, "stage selection mismatch"
	}
	schedule, err := projectSchedule(read.Schedule.EffectiveOrder, ledger)
	if err != nil || read.Schedule.FinalStage != schedule.FinalStage || !slices.Equal(read.Schedule.PendingStages, schedule.PendingStages) || len(schedule.PendingStages) == 0 || schedule.PendingStages[0] != read.CurrentStage {
		return nil, "stage is not the pending head"
	}
	if !matchesPredecessor(read, ledger) {
		return nil, "working draft predecessor mismatch"
	}
	earlier := schedule.EffectiveOrder[:slices.Index(schedule.EffectiveOrder, read.CurrentStage)]
	if !draft.InputsObserved || len(draft.Inputs) == 0 || !approvedReads(earlier, ledger, read.ApprovedInputs, draft.Inputs) {
		return nil, "current approved inputs are required"
	}
	if discussion.Unresolved {
		return nil, "Which decision should govern this stage?"
	}
	material := discussion.Material
	if discussion.InterviewRequested && (material == nil || material.Text == nil || !identified(*material.Text)) {
		return nil, "What should the requested interview contribute?"
	}
	draft.NeedsBasis = nil
	draft.AuthoringMaterial = material
	draft.Inputs = slices.Clone(draft.Inputs)
	return &draft, ""
}

func approvedReads(earlier []string, ledger bc.UC01ReviewLedger, approved, inputs []api.UC01RevisionBinding) bool {
	review := CheckedReview{Ledger: ledger}
	seen := map[string]bool{}
	for _, r := range inputs {
		if seen[r.StageName] || !slices.Contains(earlier, r.StageName) || !slices.Contains(approved, r) || !review.currentApproval(r) {
			return false
		}
		seen[r.StageName] = true
	}
	return true
}

func matchesPredecessor(read bc.UC01DraftReadSet, ledger bc.UC01ReviewLedger) bool {
	found := false
	for _, draft := range ledger.Working {
		if draft.Revision.StageName == read.CurrentStage {
			if found || read.Predecessor == nil || *read.Predecessor != draft.Revision {
				return false
			}
			found = true
		}
	}
	return found == (read.Predecessor != nil)
}
