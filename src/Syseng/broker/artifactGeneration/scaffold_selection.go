package artifactgeneration

import (
	"errors"
	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (e ScaffoldEvidence) validateSelection(d ports.WorkflowDispatch) error {
	if d.ModelEvidenceSelection == nil || *d.ModelEvidenceSelection != e.Selection {
		return errors.New("UC04 mismatched model selection")
	}
	if d.DesignReviewReadFailure != nil || d.SourceGenerationSelectionReadFailure != nil || d.RepositoryEvidenceScope != nil || d.TraceRepositoryGraph != nil {
		return errors.New("UC04 unexpected dispatch evidence")
	}
	if ptr, ok := d.Request.(*api.GenerateScaffold); ok && ptr != nil {
		d.Request = *ptr
	}
	if d.Request != (api.GenerateScaffold{Model: e.Requested}) {
		return errors.New("UC04 expected the bound scaffold request")
	}
	return nil
}
