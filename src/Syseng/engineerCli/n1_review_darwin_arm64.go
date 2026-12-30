//go:build syseng_codebasegraph && cgo

package engineerCli

/*
#cgo CFLAGS: -fblocks -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework LocalAuthentication
#include <stdlib.h>
int n1_review_prompt(const char *presentation, int cancel_fd);
int n1_review_receipt_prompt(const char *presentation, int cancel_fd);
int n1_review_decision(long response, int authenticated, int connected);
int n1_review_cancelled(long response, int connected);
*/
import "C"
import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"unsafe"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const n1ReviewBaseCommit = "9321292cea1465f13df0dedb8ce00f8c04e05b57"

var errN1ReviewNoVote = errors.New("Needs review canceled before a decision was sent")

// ReviewN1 is called by the installed engineer process after N1 enrollment.
func ReviewN1(ctx context.Context) (api.ReviewReceipt, error) {
	var empty api.ReviewReceipt
	if ctx == nil || ctx.Err() != nil || os.Geteuid() != 501 || os.Getegid() != 20 {
		return empty, errN1Unavailable
	}
	if _, ok := ctx.Deadline(); !ok {
		return empty, errN1Unavailable
	}
	noVote := false
	choose := func(ctx context.Context, offer api.UC01ApprovalOffer) (string, error) {
		choice, err := chooseN1Review(ctx, offer)
		noVote = errors.Is(err, errN1ReviewNoVote)
		return choice, err
	}
	receipt, reviewErr := broker.ReviewN1(ctx, choose)
	if noVote {
		return receipt, errN1ReviewNoVote
	}
	return presentN1ReviewOutcome(ctx, receipt, reviewErr, nativeN1ReviewReceiptPrompt)
}

func presentN1ReviewOutcome(ctx context.Context, receipt api.ReviewReceipt, reviewErr error, show func(context.Context, string) error) (api.ReviewReceipt, error) {
	if errors.Is(reviewErr, errN1ReviewNoVote) {
		return receipt, reviewErr
	}
	if ctx == nil || ctx.Err() != nil || show == nil {
		if reviewErr != nil {
			return receipt, fmt.Errorf("%w; do not resubmit this decision", reviewErr)
		}
		return receipt, fmt.Errorf("%w; do not resubmit this decision", errN1Unavailable)
	}
	var presentation string
	if reviewErr != nil {
		presentation = n1ReviewErrorPresentation(reviewErr)
	} else {
		var err error
		presentation, err = n1ReviewReceiptPresentation(receipt)
		if err != nil {
			return receipt, err
		}
	}
	if err := show(ctx, presentation); err != nil {
		if reviewErr != nil {
			return receipt, fmt.Errorf("%w; private result display failed; do not resubmit this decision: %v", reviewErr, err)
		}
		return receipt, fmt.Errorf("private result display failed; do not resubmit this decision: %w", err)
	}
	return receipt, reviewErr
}

func n1ReviewReceiptPresentation(receipt api.ReviewReceipt) (string, error) {
	switch {
	case receipt.Outcome == api.UC01OutcomeAccepted:
		return "Needs approval was recorded.", nil
	case receipt.Outcome == api.UC01OutcomeQuestion && receipt.Reason == "approval was withheld":
		return "Approval was withheld.", nil
	case receipt.Outcome == api.UC01OutcomeFailed && receipt.Offer == nil:
		if receipt.Reason == "" {
			return "Needs validation failed.\nNo authorized finding was returned.", nil
		}
		return "Needs validation failed.\n\n" + receipt.Reason, nil
	case receipt.Outcome == "":
		return "No review result was returned.\nDo not resubmit this decision.", nil
	case receipt.Reason == "":
		return fmt.Sprintf("Review result %s.", receipt.Outcome), nil
	default:
		return fmt.Sprintf("Review result %s.\nDo not resubmit this decision.\n\n%s", receipt.Outcome, receipt.Reason), nil
	}
}

func n1ReviewErrorPresentation(_ error) string {
	return "SysEng could not confirm the review outcome.\nDo not resubmit this decision."
}

func chooseN1Review(ctx context.Context, offer api.UC01ApprovalOffer) (string, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", errN1Unavailable
	}
	patch, err := readN1Patch()
	if err != nil {
		return "", errN1Unavailable
	}
	presentation, err := n1ReviewPresentation(offer, patch)
	if err != nil {
		return "", errN1Unavailable
	}
	choice, err := nativeN1ReviewPrompt(ctx, presentation)
	if errors.Is(err, errN1ReviewNoVote) {
		return "", errN1ReviewNoVote
	}
	if err != nil || ctx.Err() != nil || (choice != "approve" && choice != "withhold") {
		return "", errN1Unavailable
	}
	return choice, nil
}

func n1ReviewPresentation(offer api.UC01ApprovalOffer, patch []byte) (string, error) {
	if !pr.N1OfferMatches(offer) || len(patch) != 938 {
		return "", errN1Unavailable
	}
	digest := sha256.Sum256(patch)
	if hex.EncodeToString(digest[:]) != n1PatchHash {
		return "", errN1Unavailable
	}
	checked, err := json.MarshalIndent(offer, "", "  ")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("The broker verified this Needs offer.\nValidation: passed. The draft passed the model checks required for this offer.\n\nBase commit: %s\nChecked offer ID: %s\nDraft ID: %s\nStage: %s\nRevision key: %s\nVerified fingerprint: %s\nScope: N1 (%s)\nInputs observed: yes; upstream inputs: none\n\nExact N1 change:\n%s\n\nComplete checked offer (structured):\n%s", n1ReviewBaseCommit, offer.OfferId, offer.Draft.DraftId, offer.Draft.Revision.StageName, offer.Draft.Revision.RevisionKey, offer.Draft.Revision.Fingerprint, offer.Draft.Slices[0].ModelPart, patch, checked), nil
}

func nativeN1ReviewPrompt(ctx context.Context, presentation string) (string, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", errN1Unavailable
	}
	r, w, err := os.Pipe()
	if err != nil {
		return "", errN1Unavailable
	}
	defer r.Close()
	defer w.Close()
	stop := context.AfterFunc(ctx, func() { w.Close() })
	defer stop()
	text := C.CString(presentation)
	defer C.free(unsafe.Pointer(text))
	switch C.n1_review_prompt(text, C.int(r.Fd())) {
	case 1:
		if ctx.Err() == nil {
			return "approve", nil
		}
	case 2:
		if ctx.Err() == nil {
			return "withhold", nil
		}
	case 3:
		return "", errN1ReviewNoVote
	}
	return "", errN1Unavailable
}

func n1ReviewCancelled(response int, connected bool) bool {
	var live C.int
	if connected {
		live = 1
	}
	return C.n1_review_cancelled(C.long(response), live) != 0
}

func nativeN1ReviewReceiptPrompt(ctx context.Context, presentation string) error {
	if ctx == nil || ctx.Err() != nil {
		return errN1Unavailable
	}
	r, w, err := os.Pipe()
	if err != nil {
		return errN1Unavailable
	}
	defer r.Close()
	defer w.Close()
	stop := context.AfterFunc(ctx, func() { w.Close() })
	defer stop()
	text := C.CString(presentation)
	defer C.free(unsafe.Pointer(text))
	if C.n1_review_receipt_prompt(text, C.int(r.Fd())) != 1 || ctx.Err() != nil {
		return errN1Unavailable
	}
	return nil
}

func n1ReviewDecision(response int, authenticated, connected bool) string {
	var auth, live C.int
	if authenticated {
		auth = 1
	}
	if connected {
		live = 1
	}
	switch C.n1_review_decision(C.long(response), auth, live) {
	case 1:
		return "approve"
	case 2:
		return "withhold"
	default:
		return ""
	}
}
