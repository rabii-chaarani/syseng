package projectRecords

import (
	"context"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestRegisteredNeedsPolicyChecksRelease(t *testing.T) {
	for _, fault := range []string{"current", "attempt", "engineer", "transition", "revision", "registration", "ledger", "source", "canceled"} {
		t.Run(fault, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			store, attempt, w, _, _, reg, _ := managedFeedbackFixture(t)
			q := bc.UC01DraftRegistrationRead{Registration: reg, Exchange: bc.EvidenceExchange{InvocationId: "i", RequestId: "read"}}
			r, err := w.ReadRegistration(ctx, attempt, q, designCheck())
			if err != nil {
				t.Fatal(err)
			}
			p := RegisteredNeedsPolicy{Writer: w, Attempt: attempt, Reviewer: api.AuthenticatedCaller{Role: api.CallerRoleEngineer, ProjectId: "proj", PrincipalId: "engineer"}, Revision: "p1", Read: *r}
			switch fault {
			case "attempt":
				attempt.AttemptId = "other"
			case "engineer":
				p.Reviewer.PrincipalId = "other"
			case "transition":
				p.Writer.Anchor.Generation++
			case "revision":
				p.Revision = "other"
			case "registration", "ledger", "source":
				kind := map[string]string{"registration": registrationRecord, "ledger": designRecord, "source": draftSource}[fault]
				if _, err := store.db.Exec("DELETE FROM project_records WHERE record_type=?", kind); err != nil {
					t.Fatal(err)
				}
			case "canceled":
				cancel()
			}
			writes := 0
			found, err := p.WithCurrentPolicy(ctx, attempt, func(context.Context, bc.StoredAttemptPolicy) error { writes++; return nil })
			if fault == "current" {
				if err != nil || !found || writes != 1 {
					t.Fatalf("live release: %v %v writes=%d", found, err, writes)
				}
			} else if err == nil || writes != 0 {
				t.Fatalf("released stale finding: %v writes=%d", err, writes)
			}
		})
	}
}
