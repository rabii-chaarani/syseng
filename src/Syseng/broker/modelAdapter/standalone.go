package modeladapter

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/draftcontext"
)

// RunStandaloneDraft is selected only by a verified no-model enrollment.
// Each UC14 submission gets its own existing private validation workspace.
func (a Adapter) RunStandaloneDraft(ctx context.Context, port bc.ModelEvidencePort) error {
	if !draftcontext.IsSubmission(ctx) {
		return errors.New("missing protected draft submission")
	}
	a.standalone = true
	return a.Run(ctx, port)
}

func (a Adapter) validationSources(ctx context.Context, root string, c bc.ModelEvidenceCall) (string, []string, error) {
	if a.standalone {
		if !draftcontext.IsSubmission(ctx) || c.RegisteredDraftValidation != nil || c.Exchange == nil || c.Exchange.RequestId == "" || c.Exchange.InvocationId == "" ||
			c.ModelEntry != "model/SubmittedDraft.sysml" || len(c.Draft) != 1 || c.Draft[0].Path != c.ModelEntry {
			return "", nil, errIncompleteDraft
		}
		tool, err := a.pinnedSysML()
		return tool, nil, err
	}
	_, entry, err := modelEntry(root, c.ModelEntry)
	if err != nil {
		return "", nil, err
	}
	tool, err := a.pinnedSysML()
	if err != nil {
		return "", nil, err
	}
	sources, err := modelSources(root, entry)
	return tool, sources, err
}
