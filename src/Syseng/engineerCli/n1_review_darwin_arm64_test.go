//go:build syseng_codebasegraph && cgo

package engineerCli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestN1ReviewPresentationShowsCheckedOfferAndPinnedPatch(t *testing.T) {
	dir := os.Getenv("SYSENG_TEST_N1_DIR")
	if dir == "" {
		t.Skip("requires the approved private N1 patch")
	}
	patch, err := os.ReadFile(filepath.Join(dir, "N1.patch"))
	if err != nil {
		t.Fatal(err)
	}
	offer := api.UC01ApprovalOffer{
		OfferId: "checked-offer",
		Draft: api.UC01Draft{
			DraftId: "checked-draft",
			Revision: api.UC01RevisionBinding{
				StageName:   "Needs",
				RevisionKey: "n1-revision",
				Fingerprint: "3b99a3d68635b3eb25a03ff3fc4bee9129d2668d337b1cf5c4f1e5e49240b8a6",
			},
			InputsObserved: true,
			Slices:         []api.UC01ArtifactSlice{{SliceId: "N1", ModelPart: api.UC01ModelPartNeedsAndUseCases}},
		},
	}
	wantOffer, err := json.MarshalIndent(offer, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	got, err := n1ReviewPresentation(offer, patch)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"The broker verified this Needs offer.",
		"Validation: passed.",
		"The draft passed the model checks required for this offer.",
		"Base commit: 9321292cea1465f13df0dedb8ce00f8c04e05b57",
		"Verified fingerprint: 3b99a3d68635b3eb25a03ff3fc4bee9129d2668d337b1cf5c4f1e5e49240b8a6",
		"Checked offer ID: checked-offer",
		"Draft ID: checked-draft",
		"Exact N1 change:",
		string(wantOffer),
		string(patch),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("review presentation missing %q", want)
		}
	}
	if strings.Index(got, "Exact N1 change:") > strings.Index(got, "Complete checked offer (structured):") {
		t.Fatal("structured payload precedes the exact change")
	}
	changedPatch := append([]byte(nil), patch...)
	changedPatch[0] ^= 1
	if _, err := n1ReviewPresentation(offer, changedPatch); err == nil {
		t.Fatal("changed N1 patch was presented")
	}
	if _, err := n1ReviewPresentation(offer, append(patch, 0)); err == nil {
		t.Fatal("wrong-length N1 patch was presented")
	}
	changedOffer := offer
	changedOffer.Draft.Revision.Fingerprint = "different"
	if _, err := n1ReviewPresentation(changedOffer, patch); err == nil {
		t.Fatal("out-of-scope offer was presented")
	}
}

func TestN1ReviewDecisionRequiresAuthenticatedLiveExplicitAction(t *testing.T) {
	for _, test := range []struct {
		name          string
		response      int
		authenticated bool
		connected     bool
		want          string
	}{
		{name: "approve", response: 1001, authenticated: true, connected: true, want: "approve"},
		{name: "withhold", response: 1002, authenticated: true, connected: true, want: "withhold"},
		{name: "cancel", response: 1000, authenticated: true, connected: true},
		{name: "no default", response: 0, authenticated: true, connected: true},
		{name: "unauthenticated approval", response: 1001, connected: true},
		{name: "disconnected approval", response: 1001, authenticated: true},
		{name: "unknown response", response: 1003, authenticated: true, connected: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := n1ReviewDecision(test.response, test.authenticated, test.connected); got != test.want {
				t.Fatalf("decision = %q, want %q", got, test.want)
			}
		})
	}
}

func TestReviewN1CanceledContextDoesNotVote(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	receipt, err := ReviewN1(ctx)
	if err == nil || receipt.Outcome != "" {
		t.Fatalf("receipt=%+v err=%v", receipt, err)
	}
}
