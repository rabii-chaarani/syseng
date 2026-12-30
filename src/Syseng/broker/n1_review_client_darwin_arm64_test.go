//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"errors"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestN1PrivateReviewChoice(t *testing.T) {
	for _, mode := range []string{"approve", "withhold", "cancel", "disconnected", "stale", "invalid", "lost-reply"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			offer := api.UC01ApprovalOffer{OfferId: "checked", Draft: api.UC01Draft{DraftId: "draft", Revision: api.UC01RevisionBinding{StageName: "Needs", RevisionKey: "n1", Fingerprint: "3b99a3d68635b3eb25a03ff3fc4bee9129d2668d337b1cf5c4f1e5e49240b8a6"}, InputsObserved: true, Slices: []api.UC01ArtifactSlice{{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases}}}}
			if mode == "stale" {
				offer.Draft.Revision.Fingerprint = "different"
			}
			live := true
			prompts, writes := 0, 0
			choose := func(_ context.Context, got api.UC01ApprovalOffer) (string, error) {
				prompts++
				if got.OfferId != offer.OfferId || got.Draft.DraftId != offer.Draft.DraftId {
					t.Fatal("other offer")
				}
				switch mode {
				case "cancel":
					cancel()
				case "disconnected":
					live = false
				case "invalid":
					return "other", nil
				case "withhold":
					return "withhold", nil
				}
				return "approve", nil
			}
			exchange := func(_ context.Context, cmd api.ReviewCommand) (api.ReviewReceipt, error) {
				switch c := cmd.(type) {
				case api.ReadReviewOffer:
					if c.StageName != "Needs" {
						t.Fatal("other stage")
					}
					return api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Offer: &offer}, nil
				case api.DecideReviewOffer:
					writes++
					if c.OfferId != "checked" || c.DraftId != "draft" {
						t.Fatal("unbound vote")
					}
					if mode == "lost-reply" {
						return api.ReviewReceipt{}, errors.New("ack lost")
					}
					if mode == "withhold" && c.Choice == "withhold" {
						return api.ReviewReceipt{Outcome: api.UC01OutcomeQuestion, Reason: "approval was withheld"}, nil
					}
					if mode == "approve" && c.Choice == "approve" {
						return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted}, nil
					}
				}
				t.Fatal("unexpected operation")
				return api.ReviewReceipt{}, nil
			}
			_, err := reviewN1Choice(ctx, func() bool { return live }, exchange, choose)
			ok := mode == "approve" || mode == "withhold"
			if (err == nil) != ok || (writes == 1) != (ok || mode == "lost-reply") || writes > 1 || (prompts == 0) != (mode == "stale") {
				t.Fatalf("err=%v prompts=%d submitted=%d", err, prompts, writes)
			}
		})
	}
}
