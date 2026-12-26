package designcontrol

import (
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func stageOpeningDesign(invocation string, typed owner.UC01DesignResult, trace OpeningDesignTrace) (*brokercontracts.StagedWorkflowResult, error) {
	switch typed.Reason {
	case "required needs information is missing":
		if typed.StageEvidence != nil || trace.CaptureAction != "" || trace.OrderAction != "" {
			return nil, errors.New("unexpected evidence on missing-needs question")
		}
		if trace.Question != "" {
			typed.Reason = trace.Question
		}
	case "the next selected stage is awaiting its inputs":
		if typed.StageEvidence == nil || trace.CaptureAction != "captureRequiredInformation" || trace.OrderAction != "selectOrder" {
			return nil, errors.New("missing evidence on complete interview question")
		}
		// The provisional stage preview stays inside Design Control.
		typed.StageEvidence = nil
	default:
		return nil, errors.New("unexpected design interview question")
	}
	reply := contracts.DesignReply{Outcome: typed.Outcome, Reason: typed.Reason, StageEvidence: typed.StageEvidence, FinalEvidence: typed.FinalEvidence}
	effect, _, err := sourcepublication.ForDesignReply(invocation, reply)
	if err != nil {
		return nil, err
	}
	return &brokercontracts.StagedWorkflowResult{Reply: reply, Effects: []brokercontracts.StagedEffect{effect}}, nil
}
