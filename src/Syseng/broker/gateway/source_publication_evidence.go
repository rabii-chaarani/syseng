package gateway

// SourceWriteDisposition describes the observed result at the protected writer.
type SourceWriteDisposition struct {
	Attempted bool
	Confirmed bool
}

// SourcePublicationEvidence records the policy and write used by this invocation.
type SourcePublicationEvidence struct {
	AdmittedRevision string
	CurrentRevision  string
	Write            SourceWriteDisposition
}

// Evidence returns the settled publication evidence after Publish finishes.
func (publication *SourcePublication) Evidence() SourcePublicationEvidence {
	if publication != nil && publication.authority != nil {
		if evidence := publication.authority.evidence.Load(); evidence != nil {
			return *evidence
		}
	}
	return SourcePublicationEvidence{}
}

func (w SourceWriteDisposition) complete() bool { return w.Attempted && w.Confirmed }
