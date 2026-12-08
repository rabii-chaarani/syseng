//go:build darwin && arm64

package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	designcontrolcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const engineerReviewEnabledEnv = "SYSENG_ENABLE_ENGINEER_REVIEW"

// SetEngineerReviewHandler opts the protected review channel into typed UC01 requests.
func (handlers *UnixHandlers) SetEngineerReviewHandler(peer func(context.Context, contracts.AuthenticatedCaller, contracts.ReviewCommand) (contracts.ReviewReceipt, error)) {
	if handlers == nil || peer == nil || os.Getenv(engineerReviewEnabledEnv) != "1" {
		return
	}
	handlers.EngineerReview = func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		operation, request, err := decodeEngineerReviewEnvelope(payload)
		if err != nil {
			return nil, err
		}
		if operation == "" || len(request) == 0 || bytes.Equal(bytes.TrimSpace(request), []byte("null")) {
			return nil, errors.New("engineer.review envelope requires operation and request")
		}
		command, err := decodeEngineerReviewCommand(operation, request)
		if err != nil {
			return nil, err
		}
		receipt, err := peer(ctx, caller, command)
		if err != nil {
			return nil, err
		}
		return json.Marshal(receipt)
	}
}

func decodeEngineerReviewEnvelope(payload json.RawMessage) (string, json.RawMessage, error) {
	fields, err := decodeEngineerReviewObject(payload, "operation", "request")
	if err != nil {
		return "", nil, errors.New("invalid engineer.review envelope")
	}
	operation, err := decodeEngineerReviewString(fields["operation"])
	if err != nil {
		return "", nil, errors.New("invalid engineer.review operation")
	}
	return operation, fields["request"], nil
}

func decodeEngineerReviewObject(payload json.RawMessage, requiredFields ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	token, err := decoder.Token()
	delim, ok := token.(json.Delim)
	if err != nil || !ok || delim != '{' {
		return nil, errors.New("expected JSON object")
	}
	fields := make(map[string]json.RawMessage, len(requiredFields))
	for decoder.More() {
		token, err = decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, errors.New("invalid JSON object key")
		}
		allowed := false
		for _, required := range requiredFields {
			if key == required {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, errors.New("unknown JSON object field")
		}
		if _, exists := fields[key]; exists {
			return nil, errors.New("duplicate JSON object field")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	token, err = decoder.Token()
	delim, ok = token.(json.Delim)
	if err != nil || !ok || delim != '}' || len(fields) != len(requiredFields) {
		return nil, errors.New("incomplete JSON object")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing JSON value")
	}
	return fields, nil
}

func decodeEngineerReviewCommand(operation string, request json.RawMessage) (contracts.ReviewCommand, error) {
	switch operation {
	case "offer":
		fields, err := decodeEngineerReviewObject(request, "stageName")
		stageName, stringErr := decodeEngineerReviewString(fields["stageName"])
		if err != nil || stringErr != nil || strings.TrimSpace(stageName) == "" {
			return nil, errors.New("invalid engineer.review offer request")
		}
		return contracts.ReadReviewOffer{StageName: stageName}, nil
	case "decide":
		fields, err := decodeEngineerReviewObject(request, "offerId", "draftId", "choice")
		offerId, offerErr := decodeEngineerReviewString(fields["offerId"])
		draftId, draftErr := decodeEngineerReviewString(fields["draftId"])
		var choice designcontrolcontracts.UC01Decision
		choiceErr := json.Unmarshal(fields["choice"], &choice)
		if err != nil || offerErr != nil || draftErr != nil || choiceErr != nil || strings.TrimSpace(offerId) == "" || strings.TrimSpace(draftId) == "" || (choice != designcontrolcontracts.UC01DecisionApprove && choice != designcontrolcontracts.UC01DecisionWithhold) {
			return nil, errors.New("invalid engineer.review decision request")
		}
		return contracts.DecideReviewOffer{OfferId: offerId, DraftId: draftId, Choice: choice}, nil
	case "reopen":
		fields, err := decodeEngineerReviewObject(request, "approvedRevision")
		revision, revisionErr := decodeEngineerReviewObject(fields["approvedRevision"], "stageName", "revisionKey", "fingerprint")
		stageName, stageErr := decodeEngineerReviewString(revision["stageName"])
		revisionKey, keyErr := decodeEngineerReviewString(revision["revisionKey"])
		fingerprint, fingerprintErr := decodeEngineerReviewString(revision["fingerprint"])
		if err != nil || revisionErr != nil || stageErr != nil || keyErr != nil || fingerprintErr != nil || strings.TrimSpace(stageName) == "" || strings.TrimSpace(revisionKey) == "" || strings.TrimSpace(fingerprint) == "" {
			return nil, errors.New("invalid engineer.review reopen request")
		}
		return contracts.ReopenApprovedStage{ApprovedRevision: contracts.UC01RevisionBinding{StageName: stageName, RevisionKey: revisionKey, Fingerprint: fingerprint}}, nil
	default:
		return nil, errors.New("unknown engineer.review operation")
	}
}

func decodeEngineerReviewString(payload json.RawMessage) (string, error) {
	var value string
	if err := json.Unmarshal(payload, &value); err != nil {
		return "", err
	}
	return value, nil
}
