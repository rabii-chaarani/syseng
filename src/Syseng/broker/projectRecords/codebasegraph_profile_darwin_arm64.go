//go:build syseng_codebasegraph

package projectRecords

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	codebaseGraphBuild = true
	pilotEngineer      = "console-501"
	pilotElement       = "CBGNeeds__UsefulCodeUnderstanding___403_pnote0"
	pilotOverlay       = "3b99a3d68635b3eb25a03ff3fc4bee9129d2668d337b1cf5c4f1e5e49240b8a6"
	pilotInventory     = "1b76543671ac2d73068a0c735c06eda4d780ff86782cac4e317734846bd0edbb"
)

// The signed policy binds the exact candidate and its independent full-model
// inventory, in addition to the selector consumed by the existing Gateway.
func n1Policy(enrollment string) draftRulePolicy {
	rules, _ := json.Marshal([]installedDraftRule{{ID: "N1", Kind: "allow", SelectorKind: "element", Selector: pilotElement}})
	return draftRulePolicy{Project: pilotProject, Engineer: pilotEngineer, Enrollment: enrollment, Activation: "activation-1",
		PolicyID: pilotOverlay, Revision: pilotInventory, Snapshot: pilotSnapshot, Entry: pilotEntry, Rules: rules}
}

func checkPilotPolicy(path string, anchor DraftRuleAnchor, e draftRuleEnrollment, p draftRulePolicy) error {
	if path != pilotRecords {
		return nil
	}
	id, err := hex.DecodeString(p.Enrollment)
	if err != nil || len(id) != 32 || hex.EncodeToString(id) != p.Enrollment || bytes.Equal(e.EngineerKey, anchor.Root) {
		return errDraftDenied
	}
	expected, _ := json.Marshal(n1Policy(p.Enrollment))
	actual, _ := json.Marshal(p)
	if !bytes.Equal(expected, actual) {
		return errDraftDenied
	}
	return nil
}

func checkPilotWork(path string, w bc.UC01AffectedDraft) error {
	if path != pilotRecords {
		return nil
	}
	c := w.Candidate
	// Signer and review reads ask only for base identity. With no selectors
	// these reads cannot yield an allow decision.
	if c.Fingerprint == "" && c.StageName == "" && len(w.ModelElements)+len(w.ModelingPatterns)+len(w.CandidateSlices)+len(w.TouchedSlices)+len(w.ReadInputs) == 0 {
		return nil
	}
	if c.StageName != "Needs" || c.Fingerprint != pilotOverlay || len(w.ReadInputs) != 0 ||
		!slices.Equal(w.ModelElements, []string{pilotElement}) || !slices.Equal(w.ModelingPatterns, []string{"sysx:Note"}) ||
		!slices.Equal(w.TouchedSlices, []string{"N1"}) || !slices.Equal(w.CandidateSlices, []api.UC01ArtifactSlice{{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases}}) {
		return errDraftDenied
	}
	return nil
}

func registeredPilotStores(uid, gid int, s installation) bool {
	return uid == 461 && gid == 461 && s.Caller.ProjectId == pilotProject && s.State.Base.Scope.ProjectId == pilotProject &&
		s.State.Base.Scope.SnapshotId == pilotSnapshot && s.State.Base.ModelEntry == pilotEntry &&
		s.Records == pilotRecords && s.Journal == pilotRoot+"/journal/state.sqlite" && s.Control == pilotRoot+"/activation/state.sqlite"
}

// CheckCodebaseGraphLocation only checks the installed service registration.
// Callers still need current controller and policy evidence.
func CheckCodebaseGraphLocation(s installation) error {
	if !registeredPilotStores(os.Geteuid(), os.Getegid(), s) || !safeManagedDirectory(pilotRoot) {
		return errInstallation
	}
	return nil
}

// N1OfferMatches checks the authorized candidate after the checked review
// owner has independently established the offer and validation result.
func N1OfferMatches(o api.UC01ApprovalOffer) bool {
	d := o.Draft
	return o.OfferId != "" && d.DraftId != "" && d.Revision.RevisionKey != "" && d.Revision.StageName == "Needs" && d.Revision.Fingerprint == pilotOverlay && d.InputsObserved && len(d.Inputs) == 0 && len(d.Slices) == 1 && d.Slices[0] == (api.UC01ArtifactSlice{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases})
}
