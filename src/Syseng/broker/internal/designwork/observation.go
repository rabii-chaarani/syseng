// Package designwork carries private owner observations, never wire input.
package designwork

import (
	"context"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type Observation struct {
	Work   bc.UC01AffectedDraft
	Draft  api.UC01Draft
	Commit bc.UC01WorkingDraftSourceCommit
}

type Head struct {
	Sources  []bc.UC01WorkingDraftSource
	Version  string
	Ledger   bc.UC01ReviewLedger
	Read     bc.UC01DraftReadSet
	Previous *bc.UC01WorkingDraftSource
}

type Session struct {
	Inspect    func(context.Context, bc.ModelEvidenceCall) bc.ModelEvidenceResult
	Validation bc.ModelEvidencePortPeer
	Close      func()
}

type Open func(context.Context, []bc.UC01WorkingDraftSource, []bc.SourceFile) (Session, error)
