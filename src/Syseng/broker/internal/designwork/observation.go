// Package designwork carries private owner observations, never wire input.
package designwork

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// PendingFeedback carries no protected decision data to the submission path.
type PendingFeedback struct {
	Snapshot string
	Earlier  bool
}

func (*PendingFeedback) Error() string { return "engineer feedback pending" }

type Correction struct {
	EarlierDecision  bool
	AwaitingFeedback bool
	Version          string
	Authority        bc.UC01DraftPolicyIdentity
	Target           api.UC01RevisionBinding
	Decision         []byte
}

type DraftElementInventory struct {
	Fingerprint                     string
	ModelElements, ModelingPatterns []string
	Slices                          []api.UC01ArtifactSlice
}
type DraftInventory struct {
	Candidate  bc.UC01DraftCandidate
	Elements   map[string]DraftElementInventory
	ReadInputs []api.UC01RevisionBinding // nil means unobserved
}

type RevisionInventory struct {
	Revision api.UC01RevisionBinding
	Verified DraftInventory
}

type Reassessment struct {
	Before          bc.UC01ReviewLedger
	After           bc.UC01ReviewLedger
	AffectedStages  []string
	ScenarioUpdates *bc.UC01ScenarioAgreementUpdates
}

type Observation struct {
	Inventory    *DraftInventory
	Correction   *Correction
	Reassessed   *bc.UC01ReviewLedger
	Reassessment *Reassessment
	Pending      []string
	Work         bc.UC01AffectedDraft
	Draft        api.UC01Draft
	Commit       bc.UC01WorkingDraftSourceCommit
}

type Head struct {
	Inventory          *DraftInventory
	Correction         *Correction
	ScenarioAgreements []bc.UC01ScenarioAgreementRecord
	Sources            []bc.UC01WorkingDraftSource
	Version            string
	Ledger             bc.UC01ReviewLedger
	Read               bc.UC01DraftReadSet
	Previous           *bc.UC01WorkingDraftSource
}

type Session struct {
	Inspect    func(context.Context, bc.ModelEvidenceCall, *DraftInventory) (bc.ModelEvidenceResult, *DraftInventory)
	Validation bc.ModelEvidencePortPeer
	Close      func()
}

type Open func(context.Context, []bc.UC01WorkingDraftSource, []bc.SourceFile) (Session, error)

// DraftAdmission issues the Records write key only at Gateway forwarding.
type DraftAdmission struct {
	Invocation string
	Forward    func(bc.StagedEffect, bc.ProjectRecordUpdate) (*bc.UC01DraftWriteKey, error)
}
