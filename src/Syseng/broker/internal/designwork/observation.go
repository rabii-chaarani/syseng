// Package designwork carries private owner observations, never wire input.
package designwork

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type Observation struct {
	Work   bc.UC01AffectedDraft
	Draft  api.UC01Draft
	Commit bc.UC01WorkingDraftSourceCommit
}

type Head struct {
	Version  string
	Ledger   bc.UC01ReviewLedger
	Read     bc.UC01DraftReadSet
	Previous *bc.UC01WorkingDraftSource
}
