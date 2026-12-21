//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	designcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type finalReviewObservation struct {
	caller  contracts.AuthenticatedCaller
	command contracts.ReviewCommand
}

func TestDarwinEngineerReviewFinalConfirmationCLIWireRoundTrip(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-final", ProjectId: "project-final", Role: contracts.CallerRoleEngineer}
	wantConfirmation := contracts.UC01FinalConfirmation{
		ArchitectureReviewed:       true,
		ExpectedBehaviourConfirmed: false,
		SimplicityConfirmed:        true,
	}
	wantCommand := contracts.DecideReviewOffer{
		OfferId:           "offer-final",
		DraftId:           "draft-final",
		Choice:            designcontracts.UC01DecisionApprove,
		FinalConfirmation: &wantConfirmation,
	}
	wantReceipt := contracts.ReviewReceipt{
		Outcome: contracts.UC01OutcomeAccepted,
		Reason:  "protected final offer",
		FinalOffer: &designcontracts.UC01FinalOffer{
			ApprovalOffer: contracts.UC01ApprovalOffer{Draft: contracts.UC01Draft{
				DraftId: "draft-final",
				Slices:  modelvalue.Nonempty[contracts.UC01ArtifactSlice]{{SliceId: "slice-final", ModelPart: contracts.UC01ModelPartNeedsAndUseCases}},
				Inputs:  modelvalue.List[contracts.UC01RevisionBinding]{},
			}},
			Assembly: designcontracts.UC01Assembly{Manifest: modelvalue.List[designcontracts.UC01AssemblySlice]{}},
			ModelChecks: designcontracts.UC01CheckResult{
				Findings:   modelvalue.List[designcontracts.ValidationFinding]{},
				Recipients: modelvalue.List[brokercontracts.UC01Actor]{},
			},
			Simulations: designcontracts.UC01SimulationBatch{Results: modelvalue.List[designcontracts.UC01SimulationEvidence]{}},
		},
	}
	observed := make(chan finalReviewObservation, 1)
	var handlers broker.UnixHandlers
	handlers.SetEngineerReviewHandler(func(_ context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		observed <- finalReviewObservation{caller: caller, command: command}
		return wantReceipt, nil
	})
	socket, ctx, identities := startUC01IngressSocket(t, handlers)
	identities <- identityResult{caller: engineer}

	args := []string{
		"review", "decide", "--offer-id", wantCommand.OfferId, "--draft-id", wantCommand.DraftId, "--choice", "approve",
		"--architecture-reviewed=true", "--expected-behaviour-confirmed=false", "--simplicity-confirmed=true",
	}
	var output bytes.Buffer
	if err := engineercli.RunUnixReview(ctx, args, socket, &output); err != nil {
		t.Fatalf("run protected final review: %v", err)
	}
	var gotReceipt contracts.ReviewReceipt
	if err := json.Unmarshal(output.Bytes(), &gotReceipt); err != nil || !reflect.DeepEqual(gotReceipt, wantReceipt) {
		t.Fatalf("protected receipt = %#v, error = %v; want %#v", gotReceipt, err, wantReceipt)
	}
	select {
	case got := <-observed:
		if got.caller != engineer || !reflect.DeepEqual(got.command, wantCommand) {
			t.Fatalf("typed peer received caller=%#v command=%#v; want caller=%#v command=%#v", got.caller, got.command, engineer, wantCommand)
		}
	default:
		t.Fatal("protected final decision did not reach the typed peer")
	}
}
