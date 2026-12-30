package designwork

import (
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkingSuccessor projects an unapproved replacement without mutating the observed ledger.
// Records repeats the comparison inside its write transaction.
func WorkingSuccessor(l bc.UC01ReviewLedger, o Observation) (bc.UC01ReviewLedger, bool) {
	d := o.Draft
	if slices.Contains(l.CommittedKeys, d.Revision.RevisionKey) {
		return bc.UC01ReviewLedger{}, false
	}
	var previous *api.UC01RevisionBinding
	index := len(l.Working)
	for i, old := range l.Working {
		if old.Revision.StageName == d.Revision.StageName {
			if previous != nil {
				return bc.UC01ReviewLedger{}, false
			}
			previous = &old.Revision
			index = i
		}
	}
	if !reflect.DeepEqual(previous, o.Commit.ExpectedPrevious) {
		return bc.UC01ReviewLedger{}, false
	}
	l.Working = slices.Clone(l.Working)
	if index == len(l.Working) {
		l.Working = append(l.Working, d)
	} else {
		l.Working[index] = d
	}
	l.CommittedKeys = append(slices.Clip(l.CommittedKeys), d.Revision.RevisionKey)
	return l, true
}
