package projectRecords

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestDraftUnapprovedRead(t *testing.T) {
	_, a, w, o := draftFixture(t)
	reads := []api.UC01RevisionBinding{{StageName: "other", RevisionKey: "unknown", Fingerprint: "unapproved"}}
	o.Draft.Inputs = reads
	o.Commit.Source.ObservedInputs = reads
	o.Work.ReadInputs = reads
	if _, err := w.Edit(o)(t.Context(), a, designCheck); err == nil {
		t.Fatal("unapproved input committed")
	}
}

// A later unaffected stage retains its original approval when an earlier
// independent draft is reapproved. Use schedule order for assembly.
func TestAssemblyAfterIndependentReapproval(t *testing.T) {
	s, a, w, o := draftFixture(t)
	var ledger bc.UC01ReviewLedger
	save := func(kind, key string, value any) {
		t.Helper()
		if err := saveRecord(t.Context(), s.db, "proj", "", "", kind, key, value); err != nil {
			t.Fatal(err)
		}
	}
	order := []string{"Needs", "Independent", "Final validation"}
	schedule := firstSchedule{Version: "accepted", Schedule: bc.UC01DraftStageSchedule{EffectiveOrder: order, FinalStage: "Final validation"}}
	for _, stage := range []string{"Independent", "Needs"} {
		src := o.Commit.Source
		src.Revision.StageName = stage
		src.Revision.RevisionKey = stage
		d := o.Draft
		d.Revision = src.Revision
		ledger.Approved = append(ledger.Approved, bc.UC01ApprovedDraft{ReviewedOffer: api.UC01ApprovalOffer{OfferId: stage, Draft: d}})
		ledger.Working = append(ledger.Working, d)
		save(draftSource, stage, src)
	}
	save(designRecord, "current", ledger)
	save("design-version", "current", schedule.Version)
	save("uc01-draft-stage-schedule", "current", schedule)
	head, err := w.Assembly(t.Context(), a, designCheck())
	if err != nil || len(head.Sources) != 2 || head.Sources[0].Revision.StageName != "Needs" {
		t.Fatalf("approval chronology blocked assembly %v", err)
	}
}
