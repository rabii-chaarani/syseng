package projectRecords

import (
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestDraftRegistration(t *testing.T) {
	ctx := t.Context()
	s, a, w, o := draftFixture(t)
	src, err := w.Edit(o)(ctx, a, designCheck)
	if err != nil {
		t.Fatal(err)
	}
	v, err := readRecord[string](ctx, s.db, "proj", "", "", "design-version", "current")
	if err != nil || v == nil {
		t.Fatal(err)
	}
	reg := bc.UC01DraftValidationRegistration{Exchange: bc.EvidenceExchange{InvocationId: "i", RequestId: "register"}, EffectId: "validation", ExpectedDesignVersion: *v, Source: *src, Validation: bc.UC01DraftValidationIdentity{AttemptId: "check", Sequence: 1}}
	bad := reg
	bad.Source.Revision.RevisionKey = "other"
	if err := w.Register(ctx, a, bad, designCheck()); err == nil {
		t.Fatal("substituted revision")
	}
	if err := w.Register(ctx, a, reg, designCheck()); err != nil {
		t.Fatal(err)
	}
	if err := w.Register(ctx, a, reg, designCheck()); err == nil {
		t.Fatal("repeat submission")
	}
	read := bc.UC01DraftRegistrationRead{Registration: reg, Exchange: bc.EvidenceExchange{InvocationId: "i", RequestId: "read"}}
	got, err := w.ReadRegistration(ctx, a, read, designCheck())
	if err != nil || got == nil || got.Receipt == nil || got.CurrentDesignVersion == nil || *got.CurrentDesignVersion == *v || *got.Receipt.RegisteredDesignVersion != *got.CurrentDesignVersion || got.Receipt.RegisteredLedger.LastValidationSequence != 1 {
		t.Fatalf("registration: %+v %v", got, err)
	}
	if err := saveRecord(ctx, s.db, "proj", "", "", "design-version", "current", "stale"); err != nil {
		t.Fatal(err)
	}
	got, err = w.ReadRegistration(ctx, a, read, designCheck())
	if err != nil || got.Receipt == nil || got.CurrentDesignVersion == nil || *got.CurrentDesignVersion == *got.Receipt.RegisteredDesignVersion {
		t.Fatal("lost settlement or stale version treated as current")
	}
}
