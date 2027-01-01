package designcontrol

import (
	"crypto/sha256"
	"fmt"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (f *StandaloneFinal) assembly() (designwork.Head, owner.UC01Assembly, []bc.SourceFile, error) {
	q := f.Qualification
	var h designwork.Head
	var a owner.UC01Assembly
	if len(f.History) == 0 || !verifiedStandaloneHistory(q.Design, f.History) || !identified(q.Design, q.Fingerprint, q.Revision) || len(q.Scenarios) == 0 {
		return h, a, nil, errStandalone
	}
	last := f.History[len(f.History)-1]
	if last.ID != q.Revision || last.Fingerprint != q.Fingerprint {
		return h, a, nil, errStandalone
	}
	h.Version = last.ID
	h.Read.Schedule = &bc.UC01DraftStageSchedule{EffectiveOrder: st.StagesFor(f.History[0]), FinalStage: "Final validation"}
	a.CandidateId = q.Design
	a.Revision = api.UC01RevisionBinding{StageName: "Final validation", RevisionKey: last.ID, Fingerprint: last.Fingerprint}
	files, err := f.populateAssembly(&h.Ledger, &a)
	if err != nil || !validScenarioTerms(q.Scenarios, files[len(files)-1].Contents) {
		return h, a, nil, errStandalone
	}
	return h, a, files, nil
}

func validScenarioTerms(terms []st.Scenario, driver string) bool {
	seen := map[string]bool{}
	for _, s := range terms {
		id := s.Name + "/" + s.Schedule
		if !identified(s.Name, s.Inputs) || s.Inputs != driver || len(s.Expected) == 0 || seen[id] || (s.Schedule != "declared" && s.Schedule != "reverse") {
			return false
		}
		seen[id] = true
	}
	return true
}

func qualifiedSlices(files []bc.SourceFile, artifacts []st.Artifact) ([]api.UC01ArtifactSlice, error) {
	if len(files) > len(artifacts) {
		return nil, errStandalone
	}
	var parts []api.UC01ArtifactSlice
	for i, file := range files {
		artifact := artifacts[i]
		if file.Path != artifact.Path || len(artifact.Parts) == 0 || fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))) != artifact.SHA256 {
			return nil, errStandalone
		}
		for _, part := range artifact.Parts {
			parts = append(parts, api.UC01ArtifactSlice{SliceId: file.Path + "#" + string(part), ModelPart: part})
		}
	}
	return parts, nil
}

// Consume each approved file once, in the order pinned by the signed inventory.
func (f *StandaloneFinal) populateAssembly(ledger *bc.UC01ReviewLedger, a *owner.UC01Assembly) ([]bc.SourceFile, error) {
	var inputs []api.UC01RevisionBinding
	var files []bc.SourceFile
	for _, r := range f.History {
		if r.Status != "approved" {
			continue
		}
		parts, err := qualifiedSlices(r.Files, f.Qualification.Files[len(files):])
		if err != nil {
			return nil, err
		}
		rev := api.UC01RevisionBinding{StageName: r.Stage, RevisionKey: r.ID, Fingerprint: r.Fingerprint}
		draft := api.UC01Draft{DraftId: r.ID, Revision: rev, Inputs: slices.Clone(inputs), InputsObserved: true, Slices: parts}
		for _, part := range parts {
			a.Manifest = append(a.Manifest, owner.UC01AssemblySlice{Slice: part, SourceRevision: rev})
		}
		files = append(files, r.Files...)
		inputs = append(inputs, rev)
		ledger.Working = append(ledger.Working, draft)
		ledger.Approved = append(ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: api.UC01ApprovalOffer{Draft: draft, OfferId: r.Offer}})
		ledger.AttemptIds = append(ledger.AttemptIds, r.Offer)
	}
	if len(files) == 0 || len(files) != len(f.Qualification.Files) {
		return nil, errStandalone
	}
	return files, nil
}
