package projectRecords

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	finalReviewRecord           = "uc01-final-review"
	finalReviewAttemptRecord    = "uc01-final-review-attempt"
	finalReviewCurrentRecord    = "uc01-final-review-current"
	finalReviewCheckpointRecord = "uc01-final-review-checkpoint"
)

type savedFinalReview struct {
	Caller    api.AuthenticatedCaller
	OfferID   string
	Version   string
	Head      designwork.Head
	Authority bc.UC01DraftPolicyIdentity
	State     []byte
	Settled   bool
	Withheld  bool
	Approved  bool
}

type finalReviewAttemptBinding struct {
	Caller    api.AuthenticatedCaller
	OfferID   string
	Version   string
	Head      designwork.Head
	Authority bc.UC01DraftPolicyIdentity
}

type finalReviewPointer struct {
	Caller   api.AuthenticatedCaller
	OfferID  string
	Version  string
	Settled  bool
	Withheld bool
	Approved bool
}

type finalReviewCheckpoint struct {
	Caller    api.AuthenticatedCaller
	OfferID   string
	Version   string
	Head      designwork.Head
	Authority bc.UC01DraftPolicyIdentity
	Settled   bool
	Withheld  bool
	Approved  bool
}

type finalReviewStateMarker struct {
	Withheld *bool `json:"withheld"`
	Decision *struct {
		OfferID string `json:"offerId"`
		Choice  string `json:"choice"`
	} `json:"decision"`
}

// FinalReview keeps policy, assembly, the saved JSON state and any resulting
// checkpoint in one protected transaction. The callback must not reenter the
// store. An empty offerID reads the current presentation and can reserve a
// fresh attempt after a withheld terminal state. A nonempty offerID selects
// only that principal's immutable attempt.
func (w DraftWriter) FinalReview(
	ctx context.Context,
	caller api.AuthenticatedCaller,
	offerID string,
	apply func(designwork.Head, []byte) ([]byte, string, bool, error),
) error {
	s := w.Store
	if s == nil || caller.Role != api.CallerRoleEngineer || !validDraftIdentity(caller.PrincipalId) ||
		caller.ProjectId != w.Anchor.Project || apply == nil || (offerID != "" && !validDraftIdentity(offerID)) {
		return errDraftDenied
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil || !s.live {
		return errDraftDenied
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var current *savedFinalReview
	var currentRaw []byte
	if offerID != "" {
		current, currentRaw, err = loadScopedRecord[savedFinalReview](ctx, tx, caller, finalReviewRecord, offerID)
		if err != nil || current == nil {
			return errDraftDenied
		}
		// A settled retry retrieves history. A later reopening can invalidate
		// live status, but cannot change a decision that already committed.
		if current.Settled {
			authority, err := w.currentFinalAuthority(ctx, tx, caller, current.Head)
			if err != nil || !validSavedFinalReview(ctx, tx, *current, caller, offerID, current.Head, authority) ||
				!current.confirmed(ctx, tx) {
				return errDraftDenied
			}
			next, _, _, err := apply(current.Head, current.State)
			if next != nil {
				return errDraftDenied
			}
			return err
		}
	}
	head, err := w.assemblyHead(ctx, tx)
	if err != nil {
		return errDraftDenied
	}
	authority, err := w.currentFinalAuthority(ctx, tx, caller, head)
	if err != nil {
		return errDraftDenied
	}
	var previous []byte
	var currentPointer *finalReviewPointer
	currentPointer, err = readRecord[finalReviewPointer](ctx, tx, caller.ProjectId, "", "", finalReviewCurrentRecord, "current")
	if err != nil {
		return err
	}

	if offerID == "" {
		if currentPointer != nil && currentPointer.Version == head.Version && sameCaller(currentPointer.Caller, caller) {
			current, currentRaw, err = loadScopedRecord[savedFinalReview](ctx, tx, caller, finalReviewRecord, currentPointer.OfferID)
			if err != nil || current == nil || !validSavedFinalReview(ctx, tx, *current, caller, currentPointer.OfferID, head, authority) ||
				current.Settled != currentPointer.Settled || current.Withheld != currentPointer.Withheld || current.Approved != currentPointer.Approved ||
				(current.Settled && !current.confirmed(ctx, tx)) {
				return errDraftDenied
			}
			previous = append([]byte(nil), current.State...)
		} else if currentPointer != nil && currentPointer.Version == head.Version && !currentPointer.Withheld {
			// A presentation or approval for this version cannot be replaced by
			// a different engineer without an intervening withholding.
			return errDraftDenied
		}
	} else {
		if !validSavedFinalReview(ctx, tx, *current, caller, offerID, head, authority) {
			return errDraftDenied
		}
		previous = append([]byte(nil), current.State...)
		if currentPointer == nil || currentPointer.OfferID != offerID || currentPointer.Version != head.Version || !sameCaller(currentPointer.Caller, caller) {
			return errDraftDenied
		}
	}

	callbackHead, err := cloneAssemblyHead(head)
	if err != nil {
		return err
	}
	next, returnedOfferID, settled, err := apply(callbackHead, append([]byte(nil), previous...))
	if err != nil {
		return err
	}
	if next == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if offerID == "" {
		if current != nil && (!current.Settled || !current.Withheld) || settled {
			return errDraftDenied
		}
		withheld, approved, err := validateFinalReviewState(next, returnedOfferID, false)
		if err != nil || withheld || approved || !validDraftIdentity(returnedOfferID) {
			return errDraftDenied
		}
		if err := finalReviewAttemptAvailable(ctx, tx, caller.ProjectId, head.Ledger, returnedOfferID); err != nil {
			return errDraftDenied
		}
		row := savedFinalReview{
			Caller: caller, OfferID: returnedOfferID, Version: head.Version,
			Head: head, Authority: authority, State: append([]byte(nil), next...),
		}
		if err := insertRecordTx(ctx, tx, caller, finalReviewRecord, returnedOfferID, &row); err != nil {
			return err
		}
		binding := finalReviewAttemptBinding{Caller: caller, OfferID: returnedOfferID, Version: head.Version, Head: head, Authority: authority}
		if err := insertRecordTx(ctx, tx, api.AuthenticatedCaller{ProjectId: caller.ProjectId}, finalReviewAttemptRecord, returnedOfferID, &binding); err != nil {
			return errDraftDenied
		}
		if err := writeDesignRows(ctx, tx, caller.ProjectId, []designRow{{finalReviewCurrentRecord, "current", finalReviewPointer{
			Caller: caller, OfferID: returnedOfferID, Version: head.Version,
		}}}); err != nil {
			return err
		}
		return tx.Commit()
	}

	if current == nil || current.Settled || returnedOfferID != offerID || !settled ||
		currentPointer == nil || currentPointer.OfferID != offerID || currentPointer.Version != head.Version || !sameCaller(currentPointer.Caller, caller) {
		return errDraftDenied
	}
	withheld, approved, err := validateFinalReviewState(next, offerID, true)
	if err != nil {
		return errDraftDenied
	}
	updated := *current
	updated.State = append([]byte(nil), next...)
	updated.Settled = true
	updated.Withheld = withheld
	updated.Approved = approved
	if len(currentRaw) == 0 {
		return errDraftDenied
	}
	if err := replaceRecordTx(ctx, tx, caller, finalReviewRecord, offerID, currentRaw, &updated); err != nil {
		return err
	}
	if err := writeDesignRows(ctx, tx, caller.ProjectId, []designRow{
		{finalReviewCheckpointRecord, offerID, updated.checkpoint()},
		{finalReviewCurrentRecord, "current", finalReviewPointer{
			Caller: caller, OfferID: offerID, Version: head.Version,
			Settled: true, Withheld: withheld, Approved: approved,
		}},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

func (w DraftWriter) currentFinalAuthority(ctx context.Context, tx *sql.Tx, caller api.AuthenticatedCaller, head designwork.Head) (bc.UC01DraftPolicyIdentity, error) {
	if len(head.Sources) == 0 {
		return bc.UC01DraftPolicyIdentity{}, errDraftDenied
	}
	id, _, err := currentDraftRules(ctx, tx, w.Path, w.Anchor, bc.UC01AffectedDraft{
		Candidate: bc.UC01DraftCandidate{Base: head.Sources[0].Base},
	})
	if err != nil || id.ProjectId != caller.ProjectId || id.EngineerPrincipalId != caller.PrincipalId || !validDraftIdentity(id.EnrollmentId) {
		return bc.UC01DraftPolicyIdentity{}, errDraftDenied
	}
	return id, nil
}

func validSavedFinalReview(ctx context.Context, tx *sql.Tx, saved savedFinalReview, caller api.AuthenticatedCaller, offerID string, head designwork.Head, authority bc.UC01DraftPolicyIdentity) bool {
	binding, err := readRecord[finalReviewAttemptBinding](ctx, tx, caller.ProjectId, "", "", finalReviewAttemptRecord, offerID)
	expected := finalReviewAttemptBinding{Caller: caller, OfferID: offerID, Version: head.Version, Head: head, Authority: authority}
	return err == nil && binding != nil && reflect.DeepEqual(*binding, expected) &&
		sameCaller(saved.Caller, caller) && saved.OfferID == offerID && saved.Version == head.Version &&
		reflect.DeepEqual(saved.Head, head) && saved.Authority == authority && json.Valid(saved.State)
}

func cloneAssemblyHead(head designwork.Head) (designwork.Head, error) {
	data, err := encode(head)
	if err != nil {
		return designwork.Head{}, err
	}
	return decode[designwork.Head](data)
}

func validateFinalReviewState(raw []byte, offerID string, settled bool) (withheld, approved bool, err error) {
	if !json.Valid(raw) || !validDraftIdentity(offerID) {
		return false, false, errDraftDenied
	}
	var marker finalReviewStateMarker
	if err := json.Unmarshal(raw, &marker); err != nil || marker.Withheld == nil {
		return false, false, errDraftDenied
	}
	withheld = *marker.Withheld
	if !settled {
		if withheld || marker.Decision != nil {
			return false, false, errDraftDenied
		}
		return false, false, nil
	}
	if marker.Decision == nil || marker.Decision.OfferID != offerID {
		return false, false, errDraftDenied
	}
	switch marker.Decision.Choice {
	case "approve":
		if withheld {
			return false, false, errDraftDenied
		}
		return false, true, nil
	case "withhold":
		if !withheld {
			return false, false, errDraftDenied
		}
		return true, false, nil
	default:
		return false, false, errDraftDenied
	}
}

func finalReviewAttemptAvailable(ctx context.Context, tx *sql.Tx, project string, ledger bc.UC01ReviewLedger, offerID string) error {
	if slices.Contains(ledger.AttemptIds, offerID) {
		return errDraftDenied
	}
	used, err := readRecord[finalReviewAttemptBinding](ctx, tx, project, "", "", finalReviewAttemptRecord, offerID)
	if err != nil || used != nil {
		return errDraftDenied
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload FROM project_records WHERE project_id=? AND principal_id='' AND role='' AND record_type=?`, project, registrationRecord)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return err
		}
		prior, err := decode[registeredDraft](payload)
		if err != nil {
			return err
		}
		reg := prior.Receipt.Registration
		if prior.Attempt.AttemptId == offerID || reg.Validation.AttemptId == offerID || reg.EffectId == offerID {
			return errDraftDenied
		}
	}
	return rows.Err()
}

func (s savedFinalReview) checkpoint() finalReviewCheckpoint {
	return finalReviewCheckpoint{
		Caller: s.Caller, OfferID: s.OfferID, Version: s.Version, Head: s.Head,
		Authority: s.Authority, Settled: s.Settled, Withheld: s.Withheld, Approved: s.Approved,
	}
}

func (s savedFinalReview) confirmed(ctx context.Context, tx *sql.Tx) bool {
	withheld, approved, err := validateFinalReviewState(s.State, s.OfferID, true)
	if err != nil || withheld != s.Withheld || approved != s.Approved {
		return false
	}
	record, err := readRecord[finalReviewCheckpoint](ctx, tx, s.Caller.ProjectId, "", "", finalReviewCheckpointRecord, s.OfferID)
	return err == nil && record != nil && reflect.DeepEqual(*record, s.checkpoint())
}
