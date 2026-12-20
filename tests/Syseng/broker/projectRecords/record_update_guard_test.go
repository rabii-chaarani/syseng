package projectRecords_test

import (
	"path/filepath"
	"slices"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestExaminationIDCannotReplaceRetainedSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	owner := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "agent-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleAgent,
	}
	retained := brokercontracts.RetainedExamination{
		ExaminationId: "examination-1",
		Caller:        owner,
		Examined: brokercontracts.Examination{
			SnapshotId: "snapshot-1", Scope: "repository at revision one", Accessible: true, ClearScope: true,
			CitedEvidence: modelvalue.List[string]{}, Gaps: modelvalue.List[string]{},
		},
	}

	peer, stop := startProjectRecords(t, path)
	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: owner, Examination: &retained})
	firstReceipt := receive(t, peer.Commit)
	if firstReceipt == nil || !firstReceipt.Committed || firstReceipt.Blocker != nil {
		t.Fatalf("initial examination receipt = %+v, want committed without blocker", firstReceipt)
	}
	if retained.Examined.CitedEvidence == nil || retained.Examined.Gaps == nil {
		t.Fatal("examination fixture must preserve nonnil empty evidence lists")
	}

	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: owner, Examination: &retained})
	replayReceipt := receive(t, peer.Commit)
	if replayReceipt == nil || !replayReceipt.Committed || replayReceipt.Blocker != nil {
		t.Fatalf("identical examination replay receipt = %+v, want idempotent commit without blocker", replayReceipt)
	}

	replacement := retained
	replacement.Examined.SnapshotId = "snapshot-2"
	replacement.Examined.Scope = "repository at revision two"
	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: owner, Examination: &replacement})
	replacementReceipt := receive(t, peer.Commit)
	if replacementReceipt == nil || replacementReceipt.Committed || replacementReceipt.Blocker == nil {
		t.Fatalf("replacement examination receipt = %+v, want refusal with blocker", replacementReceipt)
	}

	readID := retained.ExaminationId
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: owner, ExaminationId: &readID})
	result := receive(t, peer.Records)
	if result == nil || result.Examination == nil || !sameRetainedExamination(*result.Examination, retained) {
		t.Fatalf("retained examination after refusal = %+v, want original %+v", result, retained)
	}
	stop()

	peer, _ = startProjectRecords(t, path)
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: owner, ExaminationId: &readID})
	result = receive(t, peer.Records)
	if result == nil || result.Examination == nil || !sameRetainedExamination(*result.Examination, retained) {
		t.Fatalf("reopened retained examination = %+v, want original %+v", result, retained)
	}
}

func TestOrdinaryRecordUpdateRejectsBlankCaller(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	owner := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleEngineer,
	}
	blankCaller := sysengcontracts.AuthenticatedCaller{ProjectId: owner.ProjectId, Role: owner.Role}
	ledger := &brokercontracts.UC01ReviewLedger{LastValidationSequence: 1}
	peer, _ := startProjectRecords(t, path)

	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: blankCaller, Design: ledger})
	receipt := receive(t, peer.Commit)
	if receipt == nil || receipt.Committed || receipt.Blocker == nil {
		t.Fatalf("blank-caller receipt = %+v, want refusal with blocker", receipt)
	}

	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: owner})
	result := receive(t, peer.Records)
	if result == nil || result.Design != nil {
		t.Fatalf("blank-caller update changed design: %+v", result)
	}
}

func TestOrdinaryRecordUpdateRejectsMixedUnhandledDraftModes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "project-records.sqlite")
	owner := sysengcontracts.AuthenticatedCaller{
		PrincipalId: "engineer-1", ProjectId: "project-1", Role: sysengcontracts.CallerRoleEngineer,
	}
	ledger := &brokercontracts.UC01ReviewLedger{LastValidationSequence: 1}
	registration := &brokercontracts.UC01DraftValidationRegistration{EffectId: "effect-1"}
	draftWrite := &brokercontracts.UC01DraftWriteKey{EffectId: "effect-1"}
	peer, _ := startProjectRecords(t, path)

	send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{
		Caller: owner, Design: ledger,
		DraftValidationRegistration: registration,
		DraftWrite:                  draftWrite,
	})
	receipt := receive(t, peer.Commit)
	if receipt == nil || receipt.Committed || receipt.Blocker == nil {
		t.Fatalf("mixed ordinary and draft-mode receipt = %+v, want refusal with blocker", receipt)
	}

	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: owner})
	result := receive(t, peer.Records)
	if result == nil || result.Design != nil {
		t.Fatalf("mixed update changed ordinary design: %+v", result)
	}
}

func sameRetainedExamination(left, right brokercontracts.RetainedExamination) bool {
	return left.ExaminationId == right.ExaminationId && left.Caller == right.Caller &&
		left.Examined.SnapshotId == right.Examined.SnapshotId && left.Examined.Scope == right.Examined.Scope &&
		left.Examined.Accessible == right.Examined.Accessible && left.Examined.ClearScope == right.Examined.ClearScope &&
		slices.Equal(left.Examined.CitedEvidence, right.Examined.CitedEvidence) &&
		slices.Equal(left.Examined.Gaps, right.Examined.Gaps)
}

func TestWhitespaceRecordIdentityIsRefused(t *testing.T) {
	peer, _ := startProjectRecords(t, filepath.Join(t.TempDir(), "records.sqlite"))
	for _, field := range []string{"principal", "project", "examination"} {
		caller := sysengcontracts.AuthenticatedCaller{PrincipalId: "agent", ProjectId: "project", Role: sysengcontracts.CallerRoleAgent}
		id := "exam"
		switch field {
		case "principal":
			caller.PrincipalId = " "
		case "project":
			caller.ProjectId = "\t"
		case "examination":
			id = " "
		}
		rec := &brokercontracts.RetainedExamination{Caller: caller, ExaminationId: id}
		send(t, peer.Update, &brokercontracts.ProjectRecordUpdate{Caller: caller, Examination: rec})
		if got := receive(t, peer.Commit); got.Committed || got.Blocker == nil {
			t.Errorf("accepted blank %s write", field)
		}
		send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: caller, ExaminationId: &id})
		if got := receive(t, peer.Records); got.Blocker == nil || got.Examination != nil {
			t.Errorf("accepted blank %s read", field)
		}
	}
}
